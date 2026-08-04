package domain

import "strings"

type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelPhone Channel = "phone"
)

type Contact struct {
	Channel Channel
	Value   string
}

func NormalizePhone(phone string) string {
	var b strings.Builder
	for i, r := range strings.TrimSpace(phone) {
		switch {
		case r == '+' && i == 0:
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		}
	}
	return b.String()
}

func NormalizeContact(c Contact) Contact {
	switch c.Channel {
	case ChannelEmail:
		c.Value = NormalizeEmail(c.Value)
	case ChannelPhone:
		c.Value = NormalizePhone(c.Value)
	}
	return c
}
