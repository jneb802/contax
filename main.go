package main

import (
	"flag"
	"fmt"
	"os"
)

func usage() {
	fmt.Fprintf(os.Stderr, `contax — CardDAV contacts CLI

Usage:
  contax list [--json]
  contax search [--json] <query>
  contax show [--json] <name>
  contax add --first <first> --last <last> [--email <email>] [--phone <phone>] [--note <note>] [--json]
  contax update [--email <email>] [--phone <phone>] [--note <note>] [--json] <name>
  contax delete <name>
`)
	os.Exit(1)
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	cfg, err := LoadConfig()
	if err != nil {
		fatal(err)
	}

	client, err := NewClient(cfg)
	if err != nil {
		fatal(err)
	}

	cmd := os.Args[1]

	switch cmd {
	case "list":
		fs := flag.NewFlagSet("list", flag.ExitOnError)
		jsonOut := fs.Bool("json", false, "output as JSON")
		fs.Parse(os.Args[2:])

		objects, err := cmdList(client)
		if err != nil {
			fatal(err)
		}
		if err := formatList(objects, *jsonOut); err != nil {
			fatal(err)
		}

	case "search":
		fs := flag.NewFlagSet("search", flag.ExitOnError)
		jsonOut := fs.Bool("json", false, "output as JSON")
		fs.Parse(os.Args[2:])

		if fs.NArg() < 1 {
			fmt.Fprintln(os.Stderr, "usage: contax search [--json] <query>")
			os.Exit(1)
		}

		objects, err := cmdSearch(client, fs.Arg(0))
		if err != nil {
			fatal(err)
		}
		if err := formatList(objects, *jsonOut); err != nil {
			fatal(err)
		}

	case "show":
		fs := flag.NewFlagSet("show", flag.ExitOnError)
		jsonOut := fs.Bool("json", false, "output as JSON")
		fs.Parse(os.Args[2:])

		if fs.NArg() < 1 {
			fmt.Fprintln(os.Stderr, "usage: contax show [--json] <name>")
			os.Exit(1)
		}

		obj, err := resolveContact(client, fs.Arg(0))
		if err != nil {
			fatal(err)
		}
		if err := formatShow(obj, *jsonOut); err != nil {
			fatal(err)
		}

	case "add":
		fs := flag.NewFlagSet("add", flag.ExitOnError)
		first := fs.String("first", "", "first name (required)")
		last := fs.String("last", "", "last name (required)")
		email := fs.String("email", "", "email address")
		phone := fs.String("phone", "", "phone number")
		note := fs.String("note", "", "note")
		jsonOut := fs.Bool("json", false, "output as JSON")
		fs.Parse(os.Args[2:])

		if *first == "" || *last == "" {
			fmt.Fprintln(os.Stderr, "usage: contax add --first <first> --last <last> [--email <email>] [--phone <phone>] [--note <note>]")
			os.Exit(1)
		}

		obj, err := cmdAdd(client, AddContactInput{
			First: *first,
			Last:  *last,
			Email: *email,
			Phone: *phone,
			Note:  *note,
		})
		if err != nil {
			fatal(err)
		}

		if *jsonOut {
			if err := formatShow(obj, true); err != nil {
				fatal(err)
			}
		} else {
			fmt.Printf("Added %s %s\n", *first, *last)
		}

	case "update":
		fs := flag.NewFlagSet("update", flag.ExitOnError)
		email := fs.String("email", "", "new email address")
		phone := fs.String("phone", "", "new phone number")
		note := fs.String("note", "", "new note")
		jsonOut := fs.Bool("json", false, "output as JSON")
		fs.Parse(os.Args[2:])

		if fs.NArg() < 1 {
			fmt.Fprintln(os.Stderr, "usage: contax update [--email <email>] [--phone <phone>] [--note <note>] [--json] <name>")
			os.Exit(1)
		}

		input := UpdateContactInput{}
		// Only set fields that were explicitly provided
		fs.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "email":
				input.Email = email
			case "phone":
				input.Phone = phone
			case "note":
				input.Note = note
			}
		})

		obj, err := cmdUpdate(client, fs.Arg(0), input)
		if err != nil {
			fatal(err)
		}

		if *jsonOut {
			if err := formatShow(obj, true); err != nil {
				fatal(err)
			}
		} else {
			fmt.Printf("Updated %s\n", fs.Arg(0))
		}

	case "delete":
		fs := flag.NewFlagSet("delete", flag.ExitOnError)
		fs.Parse(os.Args[2:])

		if fs.NArg() < 1 {
			fmt.Fprintln(os.Stderr, "usage: contax delete <name>")
			os.Exit(1)
		}

		if err := cmdDelete(client, fs.Arg(0)); err != nil {
			fatal(err)
		}
		fmt.Printf("Deleted %s\n", fs.Arg(0))

	default:
		usage()
	}
}
