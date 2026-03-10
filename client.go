package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/emersion/go-webdav/carddav"
	"github.com/icholy/digest"
)

type Client struct {
	carddav         *carddav.Client
	addressbookPath string
}

func NewClient(cfg *Config) (*Client, error) {
	httpClient := &http.Client{
		Transport: &digest.Transport{
			Username: cfg.Username,
			Password: cfg.Password,
		},
	}

	davClient, err := carddav.NewClient(httpClient, cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("creating CardDAV client: %w", err)
	}

	c := &Client{carddav: davClient}

	// Use configured path or discover it
	if cfg.AddressbookPath != "" {
		c.addressbookPath = cfg.AddressbookPath
	} else {
		path, err := c.discover()
		if err != nil {
			return nil, fmt.Errorf("discovering address book: %w", err)
		}
		c.addressbookPath = path
	}

	return c, nil
}

func (c *Client) discover() (string, error) {
	ctx := context.Background()

	principal, err := c.carddav.FindCurrentUserPrincipal(ctx)
	if err != nil {
		return "", fmt.Errorf("finding user principal: %w", err)
	}

	homeSet, err := c.carddav.FindAddressBookHomeSet(ctx, principal)
	if err != nil {
		return "", fmt.Errorf("finding address book home set: %w", err)
	}

	books, err := c.carddav.FindAddressBooks(ctx, homeSet)
	if err != nil {
		return "", fmt.Errorf("finding address books: %w", err)
	}

	if len(books) == 0 {
		return "", fmt.Errorf("no address books found")
	}

	// Use the first address book
	return books[0].Path, nil
}
