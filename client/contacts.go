package client

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Contact struct {
	MID         string
	DisplayName string
}

func (c *Client) GetContacts(ctx context.Context, mids []string) ([]Contact, error) {
	if len(mids) == 0 {
		return nil, nil
	}
	values, err := c.Talk.GetContacts(ctx, c.accessToken(), mids)
	if err != nil {
		return nil, err
	}
	contacts := make([]Contact, 0, len(values))
	for _, value := range values {
		contacts = append(contacts, Contact{MID: value.MID, DisplayName: value.DisplayName})
	}
	return contacts, nil
}

func (c *Client) GetAllContactIDs(ctx context.Context) ([]string, error) {
	result, err := c.Talk.GetAllContactIDs(ctx, c.accessToken())
	if err != nil {
		return nil, err
	}
	values, ok := result.([]any)
	if !ok {
		return nil, fmt.Errorf("getAllContactIds: unexpected result %T", result)
	}
	contacts := make([]string, 0, len(values))
	for _, value := range values {
		if mid, ok := value.(string); ok && mid != "" {
			contacts = append(contacts, mid)
		}
	}
	return contacts, nil
}

func (c *Client) EnsureFriend(ctx context.Context, target string) (bool, error) {
	return c.ensureFriend(ctx, target, "", false)
}

// EnsureFriendFromGroup only uses the group-member-list friend-add source.
// It deliberately never falls back to the ordinary AddFriendByMID method.
func (c *Client) EnsureFriendFromGroup(ctx context.Context, target, group string) (bool, error) {
	if strings.TrimSpace(group) == "" || !strings.HasPrefix(group, "c") {
		return false, errors.New("a valid group MID is required for Group Source friend add")
	}
	return c.ensureFriend(ctx, target, group, true)
}

func (c *Client) ensureFriend(ctx context.Context, target, group string, refresh bool) (bool, error) {
	if target == "" || target == c.Session.MID {
		return false, nil
	}

	if refresh {
		// Group-source operations always verify the current friend list.
		contacts, err := c.GetAllContactIDs(ctx)
		if err != nil {
			return false, err
		}
		c.contactMu.Lock()
		c.contacts = make(map[string]struct{}, len(contacts))
		for _, mid := range contacts {
			c.contacts[mid] = struct{}{}
		}
		c.contactsUntil = time.Now().Add(5 * time.Minute)
		_, cached := c.contacts[target]
		c.contactMu.Unlock()
		if cached {
			return false, nil
		}
	} else {
		c.contactMu.RLock()
		_, cached := c.contacts[target]
		cacheValid := time.Now().Before(c.contactsUntil)
		c.contactMu.RUnlock()
		if cached && cacheValid {
			return false, nil
		}
		if !cacheValid {
			contacts, err := c.GetAllContactIDs(ctx)
			if err != nil {
				return false, err
			}
			c.contactMu.Lock()
			c.contacts = make(map[string]struct{}, len(contacts))
			for _, mid := range contacts {
				c.contacts[mid] = struct{}{}
			}
			c.contactsUntil = time.Now().Add(5 * time.Minute)
			_, cached = c.contacts[target]
			c.contactMu.Unlock()
			if cached {
				return false, nil
			}
		}
	}

	var err error
	if group != "" {
		_, err = c.Talk.AddFriendByMIDFromGroup(ctx, c.accessToken(), target, group)
	} else {
		_, err = c.Talk.AddFriendByMID(ctx, c.accessToken(), target)
	}
	if err != nil {
		return false, err
	}

	c.contactMu.Lock()
	c.contacts[target] = struct{}{}
	c.contactsUntil = time.Now().Add(5 * time.Minute)
	c.contactMu.Unlock()
	return true, nil
}
