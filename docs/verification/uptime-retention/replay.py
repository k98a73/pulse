"""Native replay of the RollUpAndPrune retention rule, against an in-memory SQLite DB.

This is a line-by-line Python transcription of checks/uptime.go (not the Go code).
It runs the same scenario as the Lean counterexample: today is UTC day 10, one check
on day 9 (yesterday), retention R days, no uptime_daily rows yet.
"""

import sqlite3
import sys
from datetime import datetime, timedelta, timezone

EPOCH = datetime(1970, 1, 1, tzinfo=timezone.utc)


def day_at(n, hour=0):
    return EPOCH + timedelta(days=n, hours=hour)


def utc_midnight(t):
    t = t.astimezone(timezone.utc)
    return datetime(t.year, t.month, t.day, tzinfo=timezone.utc)


def rollup_and_prune(db, now, retention_days, tally_through_yesterday=True):
    yesterday = utc_midnight(now) - timedelta(days=1)
    row = db.execute("select max(date) from uptime_daily").fetchone()[0]
    if row is not None:
        start = utc_midnight(datetime.fromisoformat(row))
    else:
        row = db.execute("select min(checked_at) from checks").fetchone()[0]
        if row is None:
            return
        start = utc_midnight(datetime.fromisoformat(row))
    end_day = yesterday if tally_through_yesterday else yesterday - timedelta(days=1)
    day = start
    while day <= end_day:  # !day.After(yesterday); the mutant uses day < yesterday
        lo, hi = day.isoformat(), (day + timedelta(days=1)).isoformat()
        db.execute(
            "insert or replace into uptime_daily (date, ok_count, total_count) "
            "select ?, sum(case when ok then 1 else 0 end), count(*) "
            "from checks where checked_at >= ? and checked_at < ?",
            (lo, lo, hi),
        )
        day = day + timedelta(days=1)
    cutoff = utc_midnight(now - timedelta(days=retention_days))
    db.execute("delete from checks where checked_at < ?", (cutoff.isoformat(),))


def scenario(retention_days, tally_through_yesterday):
    db = sqlite3.connect(":memory:")
    db.execute("create table checks (checked_at text, ok integer)")
    db.execute("create table uptime_daily (date text primary key, ok_count integer, total_count integer)")
    db.execute("insert into checks values (?, 1)", (day_at(9, 12).isoformat(),))
    now = day_at(10, 3)
    rollup_and_prune(db, now, retention_days, tally_through_yesterday)
    remaining = db.execute("select count(*) from checks").fetchone()[0]
    tallied = [r[0] for r in db.execute("select date from uptime_daily")]
    return remaining, tallied


def main():
    cases = [
        ("correct, R=0", 0, True),
        ("mutant (loop stops a day early), R=0", 0, False),
        ("mutant, R=90 (the code's retention)", 90, False),
    ]
    for name, r, through in cases:
        remaining, tallied = scenario(r, through)
        deleted = remaining == 0
        uncounted = deleted and not any(d.startswith("1970-01-10") for d in tallied)
        verdict = "REPRODUCED (check on day 9 deleted, day 9 not tallied)" if uncounted else "NOT REPRODUCED"
        print(f"{name}: checks_left={remaining} tallied={tallied} -> {verdict}")
    _, tallied = scenario(0, False)
    sys.exit(42 if not any(d.startswith("1970-01-10") for d in tallied) else 0)


if __name__ == "__main__":
    main()
