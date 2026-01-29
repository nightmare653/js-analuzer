#!/usr/bin/env python3
"""
Cache cleanup utility for js-analyzer.
Removes cache entries older than a specified number of days.
"""

import os
import sys
import json
import time
from pathlib import Path
from datetime import datetime, timedelta

CACHE_DIR = Path(__file__).parent.parent / "backend" / "cache"
DEFAULT_RETENTION_DAYS = 7


def get_file_age_days(file_path: Path) -> float:
    """Get the age of a file in days."""
    mtime = file_path.stat().st_mtime
    age_seconds = time.time() - mtime
    return age_seconds / (24 * 3600)


def cleanup_cache(retention_days: int = DEFAULT_RETENTION_DAYS, dry_run: bool = False):
    """Remove cache files older than retention_days."""
    if not CACHE_DIR.exists():
        print(f"Cache directory not found: {CACHE_DIR}")
        return 0

    deleted_count = 0
    freed_bytes = 0

    for cache_file in sorted(CACHE_DIR.glob("*.json")):
        age = get_file_age_days(cache_file)
        if age > retention_days:
            size = cache_file.stat().st_size
            freed_bytes += size
            deleted_count += 1

            if dry_run:
                print(f"[DRY RUN] Would delete {cache_file.name} (age: {age:.1f}d, size: {size} bytes)")
            else:
                cache_file.unlink()
                print(f"Deleted {cache_file.name} (age: {age:.1f}d, size: {size} bytes)")

    if not dry_run:
        print(f"\n✅ Cleanup complete: deleted {deleted_count} files, freed {freed_bytes / (1024*1024):.2f} MB")
    else:
        print(f"\n[DRY RUN] Would delete {deleted_count} files, freeing {freed_bytes / (1024*1024):.2f} MB")

    return deleted_count


def show_stats():
    """Display cache statistics."""
    if not CACHE_DIR.exists():
        print(f"Cache directory not found: {CACHE_DIR}")
        return

    files = list(CACHE_DIR.glob("*.json"))
    total_size = sum(f.stat().st_size for f in files)
    avg_age = sum(get_file_age_days(f) for f in files) / len(files) if files else 0

    print(f"Cache Statistics:")
    print(f"  Files: {len(files)}")
    print(f"  Total size: {total_size / (1024*1024):.2f} MB")
    print(f"  Average age: {avg_age:.1f} days")
    if files:
        oldest = max(files, key=lambda f: get_file_age_days(f))
        newest = min(files, key=lambda f: get_file_age_days(f))
        print(f"  Oldest: {oldest.name} ({get_file_age_days(oldest):.1f}d)")
        print(f"  Newest: {newest.name} ({get_file_age_days(newest):.1f}d)")


if __name__ == "__main__":
    import argparse

    parser = argparse.ArgumentParser(description="Cache cleanup utility for js-analyzer")
    parser.add_argument(
        "--retention-days",
        type=int,
        default=DEFAULT_RETENTION_DAYS,
        help=f"Retention period in days (default: {DEFAULT_RETENTION_DAYS})",
    )
    parser.add_argument(
        "--dry-run",
        action="store_true",
        help="Show what would be deleted without actually deleting",
    )
    parser.add_argument(
        "--stats",
        action="store_true",
        help="Show cache statistics and exit",
    )

    args = parser.parse_args()

    if args.stats:
        show_stats()
    else:
        cleanup_cache(retention_days=args.retention_days, dry_run=args.dry_run)
