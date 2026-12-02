package main

import (
	"fmt"
	"os"
)

const usage = `gcpas - GCP Account Switcher

Usage:
  gcpas <command> [options]

Commands:
  add                          Add a new profile (interactive or via flags)
  use [profile] [--login]      Switch to a profile (interactive picker if no name given)
  list                         List all profiles
  current                      Show active profile and gcloud state
  verify [profile]             Check that auth is still valid (all profiles if none given)
  delete <profile>             Delete a profile
  init <profile>               Create a profile from current gcloud state

Options for 'add':
  --name,    -n  Profile alias
  --account, -a  GCP account email
  --project, -p  GCP project ID
  --region,  -r  Default compute region
  --zone,    -z  Default compute zone
  --domain,  -d  Domain/org label (for reference)
  --desc         Description
  --login,   -l  Trigger gcloud auth login after adding
  --skip,    -s  Skip prompts for region, zone, domain, and description

Examples:
  gcpas add --name work --account alice@company.com --project company-prod --login
  gcpas add --name personal --account alice@gmail.com --project my-proj
  gcpas use work
  gcpas use                     # interactive picker
  gcpas use work --login        # force re-auth
  gcpas list
  gcpas current
  gcpas verify                  # check auth for all profiles
  gcpas verify work
  gcpas init staging            # snapshot current gcloud state
  gcpas delete personal
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(0)
	}

	command := os.Args[1]
	args := os.Args[2:]

	var err error

	switch command {
	case "add":
		err = cmdAdd(args)
	case "use", "sw", "switch":
		err = cmdUse(args)
	case "list", "ls":
		err = cmdList()
	case "current":
		err = cmdCurrent()
	case "verify":
		err = cmdVerify(args)
	case "delete", "rm":
		err = cmdDelete(args)
	case "init":
		err = cmdInit(args)
	case "help", "--help", "-h":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", command)
		fmt.Print(usage)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
