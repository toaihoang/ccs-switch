// Package cli implements the ccs command line: argument parsing, help output
// and the user-facing commands built on the profile and claude packages.
//
// Every command is declared once in the commands table (commands.go). Help
// text, argument checks and reserved profile names are derived from it, so a
// new command needs an entry there, a cmdXxx method and a case in runCommand.
package cli
