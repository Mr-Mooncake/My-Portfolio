---
title: "linkedin-mcp: letting Claude post to LinkedIn, but only after I say yes"
date: 2026-12-07
tags: [project, go, mcp, api]
summary: "A Go MCP server on top of LinkedIn's official API: OAuth login, a draft-then-publish rule, and what LinkedIn does and does not let an app do."
---

I wanted to type "write a post about my Lem-In project" in Claude Code and have
it end up on my LinkedIn feed. linkedin-mcp is the program in between: a small
Go binary that speaks the Model Context Protocol (MCP) to Claude on one side
and LinkedIn's REST API on the other. I built it with Claude Code, phase by
phase, from a written plan.

MCP is a standard way to give an AI model tools. A server lists the tools it
has, each with a name, a description and an input schema, and the model calls
them. Claude Code starts my binary and talks to it over stdin and stdout.

## What LinkedIn lets an app do

Less than I expected. LinkedIn gives ordinary developers two self-serve
products, and everything else needs partner approval. That decided the scope
before I wrote any code.

| I wanted | Possible? | How |
| --- | --- | --- |
| Log in and read my name | Yes | Sign In with LinkedIn using OpenID Connect, `GET /v2/userinfo` |
| Publish a post | Yes | Share on LinkedIn, the `w_member_social` scope, `POST /rest/posts` |
| Attach an image | Yes | Images API, `POST /rest/images?action=initializeUpload` |
| Delete my post | Yes | `DELETE /rest/posts/{urn}` |
| Edit my headline or About | No | There is no public API for profiles |
| Read my feed or post stats | No | `r_member_social` is for approved partners only |

Tools that claim to edit your profile do it by driving a browser like a bot,
which breaks LinkedIn's terms. I did the next best thing: the tool reads my
profile from LinkedIn's own data export, Claude suggests a new headline and
About section, and I paste them in myself.

One surprise: LinkedIn makes every developer app belong to a Company Page, even
an app that only posts to a personal profile. I had to make a placeholder page
first.

## The rule: draft first, then publish

A model that can post publicly under my name needs a hard limit, not a polite
request. So the server has no "post this text" tool at all. There are two
steps:

1. `create_draft` saves the text to a local file and returns a draft ID.
2. `publish_draft` takes that ID and nothing else.

The input schema of `publish_draft` has one property, `id`, and rejects
anything extra. Claude cannot publish text that was not saved as a draft and
shown in the conversation first, and Claude Code asks me to approve the publish
call. A test checks the schema, so I can't loosen it by accident:

```go
if len(schema.Properties) != 1 || schema.Properties["id"] == nil {
	t.Errorf("publish_draft input schema = %s, want only an id", data)
}
```

`delete_post` has a similar limit. It only deletes posts this tool published,
which it knows from a local record.

## Logging in

Login is the OAuth 2.0 authorization code flow. `linkedin-mcp login` starts a
temporary web server on `127.0.0.1:8765`, prints a LinkedIn address, and waits.
I approve in the browser, LinkedIn redirects to `localhost:8765/callback` with
a code, and the program swaps the code for an access token.

Two details mattered:

- **The `state` value.** The program puts a random string in the login address
  and refuses any callback that doesn't bring it back. Without it, another site
  could send my browser to the callback with its own code.
- **No refresh token.** Self-serve apps don't get one, so the login lasts 60
  days. `whoami` shows the days left and warns in the last week.

The token is saved with file mode `0600`, and tests check that it never appears
in any output or error message.

## Post text is not plain text

LinkedIn's `commentary` field uses a format it calls "little text". Fifteen
characters are reserved, among them `( ) [ ] { } < > @ | ~ _ * #` and the
backslash, and each needs a backslash in front to show up as written. Send
`Lem-In (a Go project)` unescaped and the post can be cut short or refused.

Escaping everything has a cost: `\#golang` is no longer a hashtag. So my
escape function leaves a `#` alone when it starts a word and is followed by
letters or digits, and escapes it everywhere else:

```go
{"hashtag is kept", "Built with #golang", "Built with #golang"},
{"hash after a word", "C# and F#", `C\# and F\#`},
{"parentheses", "Lem-In (a Go project)", `Lem-In \(a Go project\)`},
```

That is a table-driven test, and this function has about thirty such cases.
It is the kind of code where I only trust the cases I wrote down.

## Testing without posting

Every test runs against a fake LinkedIn built with `httptest.NewServer`. The
client takes its base URL as a field, so a test points it at the fake server
and checks the exact headers and JSON body that would have been sent. For the
MCP layer, a real MCP client talks to the server through an in-memory
transport. No test touches the real LinkedIn or needs credentials.

## Where the docs were wrong

The docs show `locale` in the userinfo response as a string, `"en-US"`. A real
response gave me an object:

```json
"locale": { "country": "US", "language": "en" }
```

A Go struct copied from the docs would have failed to parse it. I only found
out because I saved one real response before writing the client.

## Where it stands

At the time of writing, the code is finished and its tests pass, but I have
not yet published a first real post with it. Two things are still unconfirmed
until I do: whether a self-serve app may call the newer `/rest/posts` endpoint
or has to fall back to the older `/v2/ugcPosts`, and whether a post created
right after an image upload is accepted.

## What I learned

- Check what an API allows before designing around it. The scope table came
  first, and it removed half of my original idea.
- Put safety limits in the tool's shape, not in its instructions.
- Keep every call to an outside service in one package. When LinkedIn changes
  something, one package changes.
- Save one real response early. Docs go out of date.

The code is on [GitHub](https://github.com/Mr-Mooncake/linkedin-mcp).
