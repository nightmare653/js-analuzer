package analyzer

import (
	"regexp"
	"strings"
)

func extractCognito(rep *FileReport, text string) {
	reRegion := regexp.MustCompile(`\b(us|eu|ap|sa|ca|me|af)-(east|west|south|north|central|southeast|northeast)-\d\b`)
	rep.Extracted.Cognito.Regions = appendUnique(rep.Extracted.Cognito.Regions, reRegion.FindAllString(text, 50)...)

	reUserPool := regexp.MustCompile(`\b[a-z]{2}-[a-z]+-\d_[0-9A-Za-z]{8,}\b`)
	rep.Extracted.Cognito.UserPoolIDs = appendUnique(rep.Extracted.Cognito.UserPoolIDs, reUserPool.FindAllString(text, 50)...)

	reIdentityPool := regexp.MustCompile(`\b[a-z]{2}-[a-z]+-\d:[0-9a-fA-F-]{30,}\b`)
	rep.Extracted.Cognito.IdentityPoolIDs = appendUnique(rep.Extracted.Cognito.IdentityPoolIDs, reIdentityPool.FindAllString(text, 50)...)

	reClientID := regexp.MustCompile(`(?i)\bclientid\b\s*[:=]\s*["']([0-9a-z]{18,40})["']`)
	all := reClientID.FindAllStringSubmatch(text, 50)
	for _, a := range all {
		if len(a) > 1 {
			rep.Extracted.Cognito.AppClientIDs = appendUnique(rep.Extracted.Cognito.AppClientIDs, a[1])
		}
	}

	reFlow := regexp.MustCompile(`\b(USER_PASSWORD_AUTH|ADMIN_NO_SRP_AUTH|CUSTOM_AUTH|REFRESH_TOKEN_AUTH)\b`)
	rep.Extracted.Cognito.AuthFlows = appendUnique(rep.Extracted.Cognito.AuthFlows, reFlow.FindAllString(text, 20)...)

	reIDP := regexp.MustCompile(`\bcognito-idp\.[a-z0-9-]+\.amazonaws\.com\b`)
	rep.Extracted.Cognito.IDPEndpoints = appendUnique(rep.Extracted.Cognito.IDPEndpoints, reIDP.FindAllString(text, 20)...)

	// Safe helper commands (no brute force; just config sanity guidance)
	if len(rep.Extracted.Cognito.IdentityPoolIDs) > 0 {
		for _, pool := range rep.Extracted.Cognito.IdentityPoolIDs {
			region := guessRegion(pool, rep.Extracted.Cognito.Regions)
			rep.Extracted.Cognito.SafeCommands = appendUnique(rep.Extracted.Cognito.SafeCommands,
				"aws cognito-identity get-id --identity-pool-id "+pool+" --region "+region,
				"aws cognito-identity get-credentials-for-identity --identity-id <IDENTITY_ID_FROM_GET_ID> --region "+region,
			)
		}
	}
}

func guessRegion(pool string, regions []string) string {
	// identity pool is like us-east-1:uuid
	if i := strings.Index(pool, ":"); i > 0 {
		return pool[:i]
	}
	if len(regions) > 0 {
		return regions[0]
	}
	return "us-east-1"
}
