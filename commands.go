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
	First string
	Last  string
	Email string
	Phone string
	Note  string
}

func cmdAdd(c *Client, input AddContactInput) (*carddav.AddressObject, error) {
	card := make(vcard.Card)

	uid := uuid.New().String()
	card.SetValue(vcard.FieldUID, uid)
	card.SetValue(vcard.FieldVersion, "3.0")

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
	Email *string
	Phone *string
	Note  *string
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
