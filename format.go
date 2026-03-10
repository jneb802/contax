package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/emersion/go-vcard"
	"github.com/emersion/go-webdav/carddav"
)

type ContactJSON struct {
	Name     string `json:"name"`
	Email    string `json:"email,omitempty"`
	Phone    string `json:"phone,omitempty"`
	Note     string `json:"note,omitempty"`
	Org      string `json:"org,omitempty"`
	Nickname string `json:"nickname,omitempty"`
	Timezone string `json:"timezone,omitempty"`
	Gender   string `json:"gender,omitempty"`
	Language string `json:"language,omitempty"`
	Birthday string `json:"birthday,omitempty"`
	Street   string `json:"street,omitempty"`
	City     string `json:"city,omitempty"`
	State    string `json:"state,omitempty"`
	Zip      string `json:"zip,omitempty"`
	Country  string `json:"country,omitempty"`
	Path     string `json:"path"`
}

func contactToJSON(obj carddav.AddressObject) ContactJSON {
	adr := parseADR(obj.Card.Value(vcard.FieldAddress))
	return ContactJSON{
		Name:     obj.Card.Value(vcard.FieldFormattedName),
		Email:    obj.Card.Value(vcard.FieldEmail),
		Phone:    obj.Card.Value(vcard.FieldTelephone),
		Note:     obj.Card.Value(vcard.FieldNote),
		Org:      obj.Card.Value(vcard.FieldOrganization),
		Nickname: obj.Card.Value(vcard.FieldNickname),
		Timezone: obj.Card.Value(vcard.FieldTimezone),
		Gender:   obj.Card.Value(vcard.FieldGender),
		Language: obj.Card.Value("LANG"),
		Birthday: obj.Card.Value(vcard.FieldBirthday),
		Street:   adr[0],
		City:     adr[1],
		State:    adr[2],
		Zip:      adr[3],
		Country:  adr[4],
		Path:     obj.Path,
	}
}

func formatList(objects []carddav.AddressObject, asJSON bool) error {
	if asJSON {
		items := make([]ContactJSON, len(objects))
		for i, obj := range objects {
			items[i] = contactToJSON(obj)
		}
		return json.NewEncoder(os.Stdout).Encode(items)
	}

	if len(objects) == 0 {
		fmt.Println("No contacts found.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tEMAIL\tPHONE")
	fmt.Fprintln(w, "----\t-----\t-----")
	for _, obj := range objects {
		name := obj.Card.Value(vcard.FieldFormattedName)
		email := obj.Card.Value(vcard.FieldEmail)
		phone := obj.Card.Value(vcard.FieldTelephone)
		fmt.Fprintf(w, "%s\t%s\t%s\n", name, email, phone)
	}
	return w.Flush()
}

func formatShow(obj *carddav.AddressObject, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(contactToJSON(*obj))
	}

	card := obj.Card
	var b strings.Builder

	fn := card.Value(vcard.FieldFormattedName)
	b.WriteString(fn + "\n")
	b.WriteString(strings.Repeat("─", utf8.RuneCountInString(fn)) + "\n")

	if v := card.Value(vcard.FieldEmail); v != "" {
		b.WriteString("  Email: " + v + "\n")
	}
	if v := card.Value(vcard.FieldTelephone); v != "" {
		b.WriteString("  Phone: " + v + "\n")
	}
	if v := card.Value(vcard.FieldOrganization); v != "" {
		b.WriteString("  Org:      " + v + "\n")
	}
	if v := card.Value(vcard.FieldNickname); v != "" {
		b.WriteString("  Nickname: " + v + "\n")
	}
	if v := card.Value(vcard.FieldBirthday); v != "" {
		b.WriteString("  Birthday: " + v + "\n")
	}
	if v := card.Value(vcard.FieldGender); v != "" {
		b.WriteString("  Gender:   " + v + "\n")
	}
	if v := card.Value("LANG"); v != "" {
		b.WriteString("  Language: " + v + "\n")
	}
	if v := card.Value(vcard.FieldTimezone); v != "" {
		b.WriteString("  Timezone: " + v + "\n")
	}
	adr := parseADR(card.Value(vcard.FieldAddress))
	if adr[0] != "" || adr[1] != "" || adr[2] != "" || adr[3] != "" || adr[4] != "" {
		b.WriteString("  Address:\n")
		if adr[0] != "" {
			b.WriteString("    Street:  " + adr[0] + "\n")
		}
		if adr[1] != "" {
			b.WriteString("    City:    " + adr[1] + "\n")
		}
		if adr[2] != "" {
			b.WriteString("    State:   " + adr[2] + "\n")
		}
		if adr[3] != "" {
			b.WriteString("    Zip:     " + adr[3] + "\n")
		}
		if adr[4] != "" {
			b.WriteString("    Country: " + adr[4] + "\n")
		}
	}
	if v := card.Value(vcard.FieldNote); v != "" {
		b.WriteString("  Note:     " + v + "\n")
	}

	fmt.Print(b.String())
	return nil
}
