---
title: "VULN-SCAN: one command for a whole vulnerability assessment"
date: 2026-08-23
tags: [project, security, python]
summary: "A Python CLI that runs Nmap, Greenbone, Nikto, OWASP ZAP and SQLMap as one pipeline and writes a single combined report."
---

A vulnerability assessment usually means running five tools by hand, each with
its own flags and output format, and then stitching the results together.
VULN-SCAN is an automated vulnerability assessment system I built to do that in
one command.

## What it does

You give it a target (an IP, a hostname or a whole subnet) and choose which
tools to run. It then works through them in order:

- **Nmap** finds live hosts, open ports and the services behind them.
- **Greenbone/OpenVAS** runs a full CVE scan against what Nmap found.
- **Nikto** checks web servers for known issues and misconfigurations.
- **OWASP ZAP** spiders the web app, then runs a passive scan and, if asked,
  an active one.
- **SQLMap** tests for SQL injection and fingerprints the database.

Every result goes into one report, printed to the terminal and saved as a file.

## How it's built

Each tool has its own module under `scanner/`, all with the same shape: take the
target and options, run the tool, and return structured findings. A separate
`reporter/` module merges those findings into the final report. This kept the
tools independent, so adding or swapping one didn't touch the others.

Flags pick the tools: `--all` for everything, or `--nmap --nikto` for a quick
pass. Safer, passive-only runs are possible by leaving out the active ZAP scan
and SQLMap. The whole stack runs in Docker with docker-compose, so ZAP and
Greenbone don't need to be installed by hand.

## Where I tested it

Only on deliberately vulnerable lab targets I ran myself: DVWA, OWASP Juice
Shop and a Metasploitable VM. Scanning systems you don't own or have permission
to test is illegal, so the lab is the right place for a tool like this.

## What I learned

- How the common assessment tools fit together, and what each one is good at.
- Reading and ranking findings with CVSS scores instead of treating every
  alert as equally urgent.
- Wrapping command-line tools from Python and turning their very different
  outputs into one format.

The code is in a private repository, so there's no public link for this one.
