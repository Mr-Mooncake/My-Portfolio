---
title: "VULN-SCAN"
summary: "A Python CLI that runs Nmap, Greenbone, Nikto, OWASP ZAP and SQLMap as one scanning and reporting pipeline."
stack: [python, docker, nmap, owasp-zap, sqlmap]
image: "/static/img/projects/vuln-scan.png"
weight: 1
---

An automated vulnerability assessment system. One command discovers hosts and
services, runs web and CVE scans, tests for SQL injection, and writes a single
combined report.

## What it does

- Host discovery, port scanning and service detection with Nmap
- Full CVE scans through Greenbone/OpenVAS
- Web server checks with Nikto, plus an OWASP ZAP spider, passive and active scan
- SQL injection detection and database fingerprinting with SQLMap
- Aggregated results printed to the terminal and saved as a report file
- Runs in Docker with docker-compose
