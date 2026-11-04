// Package claude reads and writes the Claude Code login stored on disk and runs
// the Claude Code CLI ("claude auth ...").
//
// A login lives in two files: the OAuth tokens in .credentials.json and the
// account record under the "oauthAccount" key of .claude.json. [Session] keeps
// both as raw JSON, so fields this package does not know about survive a
// read-modify-write cycle.
package claude
