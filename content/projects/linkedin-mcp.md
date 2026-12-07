---
title: "linkedin-mcp"
summary: "A Go MCP server that lets Claude draft LinkedIn posts and publish them through LinkedIn's official API, only after I approve the text."
stack: [go, mcp, oauth2, linkedin-api]
repo: "https://github.com/Mr-Mooncake/linkedin-mcp"
image: ""
weight: 1
---

A small Go program that connects Claude Code to a LinkedIn account over the
Model Context Protocol. Claude writes a draft, I read it, and it is published
only when I say yes.

## What it does

- Logs in with OAuth 2.0 and keeps the token in a file only I can read
- Saves posts as local drafts, then publishes one by its draft ID
- Attaches an image or a link card to a post
- Deletes posts it published
- Reads my profile from LinkedIn's data export so Claude can suggest rewrites

## LinkedIn APIs it uses

- **Sign In with LinkedIn using OpenID Connect**: the `openid profile email`
  scopes and `GET /v2/userinfo`, to find out who is logged in
- **Share on LinkedIn**: the `w_member_social` scope, which allows posting
- **Posts API**: `POST /rest/posts` to publish and `DELETE /rest/posts/{urn}`
  to remove a post
- **Images API**: `POST /rest/images?action=initializeUpload`, then a `PUT` of
  the file to the upload URL

LinkedIn has no public API for editing a profile or reading a feed, so the
tool does neither.

## What I learned

The OAuth authorization code flow with a `state` check, LinkedIn's "little
text" escaping rules, writing an MCP server with the official Go SDK, and
testing an API client against `httptest` servers instead of the real service.
