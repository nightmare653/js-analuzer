import streamlit as st
import requests
from requests.adapters import HTTPAdapter
from urllib3.util import Retry
import json
import os
from collections import Counter

st.set_page_config(page_title="JS Analyzer", layout="wide")

DEFAULT_BACKEND = os.environ.get("BACKEND_URL", "http://localhost:8080")

# HTTP session with retries for transient errors
session = requests.Session()
retries = Retry(total=3, backoff_factor=0.5, status_forcelist=[429, 500, 502, 503, 504])
adapter = HTTPAdapter(max_retries=retries)
session.mount("http://", adapter)
session.mount("https://", adapter)

st.title("🕵️ JS Analyzer — JS File Analysis (Go backend + Streamlit GUI)")
st.caption("Upload JS or scan 1..N JS URLs. Includes sourcemaps, chunk following, endpoint bucketing, secrets, Cognito, headers, and report-ready output.")

with st.sidebar:
    st.header("Backend")
    backend_url = st.text_input("API Base", DEFAULT_BACKEND)
    colA, colB = st.columns(2)
    with colA:
        if st.button("Ping /health"):
            try:
                r = session.get(f"{backend_url}/health", timeout=5)
                st.success(r.text)
            except Exception as e:
                st.error(str(e))
    with colB:
        if st.button("Show Checks"):
            try:
                r = session.get(f"{backend_url}/checks", timeout=10)
                try:
                    st.write(r.json())
                except ValueError:
                    st.write(r.text)
            except Exception as e:
                st.error(str(e))


    st.divider()
    st.subheader("Asset Graph Limits")
    max_depth = st.slider("Max depth", 0, 3, 2)
    max_assets = st.slider("Max assets", 5, 80, 30)

tab1, tab2 = st.tabs(["📤 Upload JS Files", "🔗 Analyze JS URLs (with progress)"])

def severity_badge(sev: str) -> str:
    return {
        "CRITICAL": "🔴 CRITICAL",
        "HIGH": "🟠 HIGH",
        "MEDIUM": "🟡 MEDIUM",
        "LOW": "🟢 LOW",
        "INFO": "🔵 INFO",
    }.get(sev, sev)

def executive_summary(results):
    all_findings = []
    for r in results:
        if not isinstance(r, dict):
            continue
        findings = r.get("findings") or []
        if isinstance(findings, list):
            all_findings.extend(findings)

    sev_counts = Counter([f.get("severity", "INFO") for f in all_findings])
    top = sorted(all_findings, key=lambda x: ["INFO","LOW","MEDIUM","HIGH","CRITICAL"].index(x.get("severity","INFO")), reverse=True)[:15]

    st.subheader("📌 Executive Summary")
    c1, c2, c3, c4, c5 = st.columns(5)
    c1.metric("Critical", sev_counts.get("CRITICAL", 0))
    c2.metric("High", sev_counts.get("HIGH", 0))
    c3.metric("Medium", sev_counts.get("MEDIUM", 0))
    c4.metric("Low", sev_counts.get("LOW", 0))
    c5.metric("Info", sev_counts.get("INFO", 0))

    if top:
        st.markdown("### Top Findings (across all files)")
        for f in top:
            st.markdown(f"**{severity_badge(f.get('severity'))}** `{f.get('category')}` — {f.get('title')}")
            if f.get("location"):
                st.caption(f"Location: {f.get('location')}")
            if f.get("evidence"):
                st.code(f.get("evidence"))
            if f.get("impact"):
                st.write("Impact:", f.get("impact"))
            if f.get("how_to_verify"):
                st.write("How to verify:", f.get("how_to_verify"))
            if f.get("remediation"):
                st.write("Fix:", f.get("remediation"))
            st.divider()

def render_results(resp):
    checks = resp.get("checks", [])
    results = resp.get("results", []) or []
    # filter out any None or non-dict items to avoid rendering errors
    results = [r for r in results if isinstance(r, dict)]
    errors = resp.get("errors", [])

    if errors:
        st.warning("Some errors occurred:")
        for e in errors:
            st.code(e)

    st.subheader("✅ Checks Performed (backend)")
    st.write(checks)

    if results:
        executive_summary(results)

    st.subheader(f"📄 File Reports ({len(results)})")
    for i, rep in enumerate(results, start=1):
        title = f"{i}. {rep.get('name')} — Score {rep.get('summary', {}).get('score')} — {rep.get('source')}"
        with st.expander(title, expanded=(i == 1)):
            c1, c2, c3, c4 = st.columns(4)
            c1.metric("Size", rep.get("size_bytes", 0))
            c2.metric("Findings", rep.get("summary", {}).get("total", 0))
            c3.metric("Risk Score", rep.get("summary", {}).get("score", 0))
            c4.metric("Minified?", "Yes" if rep.get("minified_likely") else "No")

            st.write("SHA256:", rep.get("sha256", ""))
            if rep.get("entropy_hint"):
                st.write("Entropy hint:", rep.get("entropy_hint"))

            st.markdown("### Findings")
            findings = rep.get("findings", [])
            if not findings:
                st.info("No findings detected. Still manually verify.")
            else:
                for f in findings:
                    st.markdown(f"**{severity_badge(f.get('severity'))}** `{f.get('category')}` — {f.get('title')} _(confidence: {f.get('confidence')})_")
                    if f.get("location"):
                        st.caption(f"Location: {f.get('location')}")
                    if f.get("evidence"):
                        st.code(f.get("evidence"))
                    if f.get("impact"):
                        st.write("Impact:", f.get("impact"))
                    if f.get("how_to_verify"):
                        st.write("How to verify:", f.get("how_to_verify"))
                    if f.get("remediation"):
                        st.write("Remediation:", f.get("remediation"))
                    st.divider()

            extracted = rep.get("extracted_data", {})
            st.markdown("### Extracted Data")
            left, right = st.columns(2)
            with left:
                st.write("Endpoint buckets:", extracted.get("endpoint_buckets", {}))
                st.write("Query params:", extracted.get("query_parameters", []))
                st.write("Param risk hints:", extracted.get("param_risk_hints", {}))
                st.write("WebSockets:", extracted.get("websockets", []))
                st.write("GraphQL:", extracted.get("graphql_endpoints", []))
            with right:
                st.write("URLs (first 80):", extracted.get("urls", [])[:80])
                st.write("Hosts (first 80):", extracted.get("hosts", [])[:80])
                st.write("Libraries:", extracted.get("library_fingerprints", []))
                st.write("Versions:", extracted.get("library_versions", []))
                st.write("Cloud refs:", extracted.get("cloud_refs", []))

            st.markdown("### Source Maps")
            sm = extracted.get("sourcemap", {})
            st.write(sm)

            st.markdown("### Asset Graph")
            ag = extracted.get("asset_graph", {})
            st.write(ag)

            st.markdown("### AWS Cognito")
            cog = extracted.get("cognito", {})
            st.write(cog)

    st.subheader("⬇️ Download Full JSON Report")
    st.download_button(
        "Download js_analyzer_report.json",
        data=json.dumps(resp, indent=2).encode("utf-8"),
        file_name="js_analyzer_report.json",
        mime="application/json",
    )

with tab1:
    st.write("Upload one or more `.js` files.")
    uploads = st.file_uploader("Select JS files", type=["js", "txt"], accept_multiple_files=True)

    if st.button("Analyze Uploaded Files"):
        if not uploads:
            st.error("Upload at least one file.")
        else:
            files = []
            for up in uploads:
                # guard memory: warn on large uploads
                data = up.getvalue()
                if len(data) > 10 * 1024 * 1024:
                    st.warning(f"Skipping {up.name}: file too large (>10MB)")
                    continue
                files.append(("files", (up.name, data, "application/javascript")))
            try:
                r = session.post(f"{backend_url}/analyze/upload", files=files, timeout=300)
                r.raise_for_status()
                try:
                    render_results(r.json())
                except ValueError:
                    st.error("Backend returned non-JSON response")
            except Exception as e:
                st.error(str(e))

with tab2:
    st.write("Paste one URL per line (single or multiple). This mode shows progress by analyzing one-by-one.")
    urls_text = st.text_area("JS URLs", height=220, placeholder="https://example.com/assets/app.js\nhttps://cdn.example.com/main.js")
    urls = [u.strip() for u in urls_text.splitlines() if u.strip()]

    if st.button("Analyze URLs"):
        if not urls:
            st.error("Paste at least one URL.")
        else:
            prog = st.progress(0)
            all_results = []
            all_errors = []
            checks = []
            for idx, u in enumerate(urls, start=1):
                prog.progress(int((idx - 1) / len(urls) * 100))
                try:
                        resp = session.post(
                            f"{backend_url}/analyze/one_url",
                            json={"url": u, "max_depth": max_depth, "max_assets": max_assets},
                            timeout=300,
                        )
                        resp.raise_for_status()
                        try:
                            j = resp.json()
                        except ValueError:
                            all_errors.append(f"{u}: backend returned non-JSON response")
                            continue
                        if not checks:
                            checks = j.get("checks", []) or []
                        res = j.get("results") or []
                        if isinstance(res, list):
                            # only append dict results
                            all_results.extend([r for r in res if isinstance(r, dict)])
                        all_errors.extend(j.get("errors", []) or [])
                except Exception as e:
                    all_errors.append(f"{u}: {e}")

            prog.progress(100)

            merged = {
                "started_at": "client-batch",
                "checks": checks,
                "results": all_results,
                "errors": all_errors,
            }
            render_results(merged)

mode = st.sidebar.selectbox("Scan mode", ["Safe", "Balanced", "Aggressive"], index=0)

if mode == "Safe":
    rps = 1.0
    burst = 2
    phc = 1
    max_retries = 1
    backoff = 900
elif mode == "Balanced":
    rps = 1.5
    burst = 3
    phc = 2
    max_retries = 1
    backoff = 700
else:
    rps = 3.0
    burst = 6
    phc = 4
    max_retries = 2
    backoff = 500

st.sidebar.markdown("### Throttling (per host)")
rps = st.sidebar.slider("Requests/sec (RPS)", 0.2, 10.0, float(rps), 0.1)
burst = st.sidebar.slider("Burst", 1, 20, int(burst), 1)
phc = st.sidebar.slider("Per-host concurrency", 1, 10, int(phc), 1)

st.sidebar.markdown("### Retries / Backoff")
max_retries = st.sidebar.slider("Max retries", 0, 5, int(max_retries), 1)
backoff = st.sidebar.slider("Backoff base (ms)", 200, 3000, int(backoff), 50)
