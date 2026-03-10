package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/emersion/go-vcard"
	"github.com/emersion/go-webdav/carddav"
	"github.com/google/uuid"
)

func cmdList(c *Client) ([]carddav.AddressObject, error) {
	query := &carddav.AddressBookQuery{
		DataRequest: carddav.AddressDataRequest{AllProp: true},
	}
	return c.carddav.QueryAddressBook(context.Background(), c.addressbookPath, query)
}

func cmdSearch(c *Client, term string) ([]carddav.AddressObject, error) {
	query := &carddav.AddressBookQuery{
		DataRequest: carddav.AddressDataRequest{AllProp: true},
		PropFilters: []carddav.PropFilter{{
			Name: "FN",
			TextMatches: []carddav.TextMatch{{
				Text:      term,
				MatchType: carddav.MatchContains,
			}},
		}},
	}
	return c.carddav.QueryAddressBook(context.Background(), c.addressbookPath, query)
}

// resolveContact finds a single contact by name. Errors on 0 or multiple matches.
func resolveContact(c *Client, name string) (*carddav.AddressObject, error) {
	results, err := cmdSearch(c, name)
	if err != nil {
		return nil, err
	}

	// Try exact match first
	var exact []carddav.AddressObject
	for _, obj := range results {
		fn := obj.Card.Value(vcard.FieldFormattedName)
		if strings.EqualFold(fn, name) {
			exact = append(exact, obj)
		}
	}

	if len(exact) == 1 {
		return &exact[0], nil
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no contact found matching %q", name)
	}
	if len(results) == 1 {
		return &results[0], nil
	}

	// Multiple matches — list them in the error
	var names []string
	for _, obj := range results {
		names = append(names, obj.Card.Value(vcard.FieldFormattedName))
	}
	return nil, fmt.Errorf("multiple contacts match %q: %s — be more specific", name, strings.Join(names, ", "))
}

type AddContactInput struct {
	First    string
	Last     string
	Email    string
	Phone    string
	Note     string
	Nickname string
	Timezone string
	Gender   string
	Language string
	Birthday string
	Street   string
	City     string
	State    string
	Zip      string
	Country  string
}

func cmdAdd(c *Client, input AddContactInput) (*carddav.AddressObject, error) {
	card := make(vcard.Card)

	uid := uuid.New().String()
	card.SetValue(vcard.FieldUID, uid)
	card.SetValue(vcard.FieldVersion, "4.0")

	fn := strings.TrimSpace(input.First + " " + input.Last)
	card.SetValue(vcard.FieldFormattedName, fn)
	card.Set(vcard.FieldName, &vcard.Field{
		Value: input.Last + ";" + input.First + ";;;",
	})

	if input.Email != "" {
		card.Set(vcard.FieldEmail, &vcard.Field{
			Value:  input.Email,
			Params: vcard.Params{"TYPE": {"work"}},
		})
	}

	if input.Phone != "" {
		card.Set(vcard.FieldTelephone, &vcard.Field{
			Value:  input.Phone,
			Params: vcard.Params{"TYPE": {"cell"}},
		})
	}

	if input.Note != "" {
		card.SetValue(vcard.FieldNote, input.Note)
	}

	if input.Nickname != "" {
		card.SetValue(vcard.FieldNickname, input.Nickname)
	}

	if input.Timezone != "" {
		card.SetValue(vcard.FieldTimezone, input.Timezone)
	}

	if input.Gender != "" {
		card.SetValue(vcard.FieldGender, input.Gender)
	}

	if input.Language != "" {
		card.SetValue("LANG", input.Language)
	}

	if input.Birthday != "" {
		card.SetValue(vcard.FieldBirthday, input.Birthday)
	}

	if input.Street != "" || input.City != "" || input.State != "" || input.Zip != "" || input.Country != "" {
		adr := ";;" + input.Street + ";" + input.City + ";" + input.State + ";" + input.Zip + ";" + input.Country
		card.Set(vcard.FieldAddress, &vcard.Field{
			Value:  adr,
			Params: vcard.Params{"TYPE": {"home"}},
		})
	}

	path := c.addressbookPath + uid + ".vcf"
	_, err := c.carddav.PutAddressObject(context.Background(), path, card)
	if err != nil {
		return nil, fmt.Errorf("creating contact: %w", err)
	}

	// Re-fetch to get the complete object from server
	obj, err := c.carddav.GetAddressObject(context.Background(), path)
	if err != nil {
		return nil, fmt.Errorf("fetching created contact: %w", err)
	}

	return obj, nil
}

type UpdateContactInput struct {
	Email    *string
	Phone    *string
	Note     *string
	Nickname *string
	Timezone *string
	Gender   *string
	Language *string
	Birthday *string
	Street   *string
	City     *string
	State    *string
	Zip      *string
	Country  *string
}

func cmdUpdate(c *Client, name string, input UpdateContactInput) (*carddav.AddressObject, error) {
	obj, err := resolveContact(c, name)
	if err != nil {
		return nil, err
	}

	card := obj.Card

	if input.Email != nil {
		card.Set(vcard.FieldEmail, &vcard.Field{
			Value:  *input.Email,
			Params: vcard.Params{"TYPE": {"work"}},
		})
	}

	if input.Phone != nil {
		card.Set(vcard.FieldTelephone, &vcard.Field{
			Value:  *input.Phone,
			Params: vcard.Params{"TYPE": {"cell"}},
		})
	}

	if input.Note != nil {
		card.SetValue(vcard.FieldNote, *input.Note)
	}

	if input.Nickname != nil {
		card.SetValue(vcard.FieldNickname, *input.Nickname)
	}

	if input.Timezone != nil {
		card.SetValue(vcard.FieldTimezone, *input.Timezone)
	}

	if input.Gender != nil {
		card.SetValue(vcard.FieldGender, *input.Gender)
	}

	if input.Language != nil {
		card.SetValue("LANG", *input.Language)
	}

	if input.Birthday != nil {
		card.SetValue(vcard.FieldBirthday, *input.Birthday)
	}

	// For address fields, merge with existing ADR
	if input.Street != nil || input.City != nil || input.State != nil || input.Zip != nil || input.Country != nil {
		parts := parseADR(card.Value(vcard.FieldAddress))
		if input.Street != nil {
			parts[0] = *input.Street
		}
		if input.City != nil {
			parts[1] = *input.City
		}
		if input.State != nil {
			parts[2] = *input.State
		}
		if input.Zip != nil {
			parts[3] = *input.Zip
		}
		if input.Country != nil {
			parts[4] = *input.Country
		}
		adr := ";;" + parts[0] + ";" + parts[1] + ";" + parts[2] + ";" + parts[3] + ";" + parts[4]
		card.Set(vcard.FieldAddress, &vcard.Field{
			Value:  adr,
			Params: vcard.Params{"TYPE": {"home"}},
		})
	}

	_, err = c.carddav.PutAddressObject(context.Background(), obj.Path, card)
	if err != nil {
		return nil, fmt.Errorf("updating contact: %w", err)
	}

	// Re-fetch to get the complete object from server
	updated, err := c.carddav.GetAddressObject(context.Background(), obj.Path)
	if err != nil {
		return nil, fmt.Errorf("fetching updated contact: %w", err)
	}

	return updated, nil
}

func cmdDelete(c *Client, name string) error {
	obj, err := resolveContact(c, name)
	if err != nil {
		return err
	}

	if err := c.carddav.RemoveAll(context.Background(), obj.Path); err != nil {
		return fmt.Errorf("deleting contact: %w", err)
	}

	return nil
}

// parseADR splits a vCard ADR value into [street, city, state, zip, country].
// ADR format: pobox;extended;street;city;state;zip;country
func parseADR(adr string) [5]string {
	parts := strings.Split(adr, ";")
	var result [5]string
	// Skip pobox (0) and extended (1), map street(2) city(3) state(4) zip(5) country(6)
	for i := 0; i < 5; i++ {
		if i+2 < len(parts) {
			result[i] = parts[i+2]
		}
	}
	return result
}
