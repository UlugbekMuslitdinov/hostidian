# Goal: ship gate (last round before commit/merge)

- Answer: should anything in this change not ship?
- Qualifies:
  - executable-code defect: OAuth flow broken for ChatGPT/Claude/other MCP clients, security hole, a fix that misses its finding or regresses the flow
  - a test that does not pin what it claims
  - doc/contract contradiction that would mislead an agent or operator
- Does not qualify: style, naming, nice-to-haves
- Finding nothing is a valid answer
