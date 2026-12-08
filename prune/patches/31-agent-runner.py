#!/usr/bin/env python3
"""The runner special-cases the MongoDB arbiter error; with the MongoDB actions pruned there is nothing to special-case. Idempotent."""
p = "agent/runner/runner.go"
s = open(p).read()
old = """			if errors.Is(err, actions.ErrMongoDBArbiter) {
				// Advisors run such queries on every check run, and they can never succeed.
				l.Debugf("Action terminated with error: %+v", err)
			} else {
				l.Warnf("Action terminated with error: %+v", err)
			}
"""
new = """			l.Warnf("Action terminated with error: %+v", err)
"""
s = s.replace(old, new)
open(p, "w").write(s)
