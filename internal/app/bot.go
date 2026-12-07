package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
	"github.com/spikenardco/seedbed/internal/database/sqlc"
	"github.com/spikenardco/ziph-go"
)

func (app *application) reply(ctx context.Context, event ziph.MessageReceivedEvent) error {
	message := event.Message
	var selectionID string

	if message.Selection != nil {
		selectionID = message.Selection.ID
	}

	queries := sqlc.New(app.db)
	eventID, parseErr := strconv.ParseInt(selectionID, 10, 64)
	var reply ziph.SendMessageInput
	var conversation *sqlc.Conversation

	switch {
	case parseErr == nil:
		reply.Text = "That event is no longer available. Browse events again."
		current, err := queries.StartConversation(ctx, sqlc.StartConversationParams{
			Phone: message.SenderPhone, EventID: eventID,
		})
		if errors.Is(err, sql.ErrNoRows) {
			break
		}
		if err != nil {
			return fmt.Errorf("start conversation: %w", err)
		}

		conversation = &current
	case selectionID == "confirm":
		reply.Text = "This confirmation is no longer active. Return to the main menu to start again."
		registration, err := app.confirmRegistration(ctx, message.SenderPhone)

		if errors.Is(err, sql.ErrNoRows) {
			break
		}
		if err != nil {
			return fmt.Errorf("confirm registration: %w", err)
		}

		reply.Text = fmt.Sprintf("Registration saved for %s. No payment has been taken.", registration.Name)
		reply.Actions = []ziph.MessageAction{{ID: "menu", Label: "Main Menu"}}
	case selectionID == "browse":
		catalogue, err := queries.ListEvents(ctx)
		if err != nil {
			return fmt.Errorf("list events: %w", err)
		}

		if len(catalogue) == 0 {
			reply.Text = "No events are available right now. Please check again later."
			break
		}

		options := make([]ziph.MenuOption, 0, len(catalogue))
		for _, event := range catalogue {
			price := "Free"
			if event.Price != 0 {
				price = fmt.Sprintf("%d", event.Price)
			}

			options = append(options, ziph.MenuOption{
				ID:          strconv.FormatInt(event.ID, 10),
				Label:       event.Name,
				Description: fmt.Sprintf("Price: %s - %d spaces - %s", price, event.Capacity, event.Venue),
			})
		}

		reply.Text = "Available Events"
		reply.Menu = &ziph.MessageMenu{Label: "View Events", Options: options}
	case selectionID == "tickets":
		tickets, err := queries.ListRegistrations(ctx, message.SenderPhone)

		if err != nil {
			return fmt.Errorf("list registrations: %w", err)
		}

		if len(tickets) == 0 {
			reply.Text = "You don't have any tickets yet. Browse Events to register."
			reply.Actions = []ziph.MessageAction{{ID: "menu", Label: "Main Menu"}}
			break
		}

		options := make([]ziph.MenuOption, 0, len(tickets))

		for _, ticket := range tickets {
			startsAt, err := time.Parse(time.RFC3339, ticket.StartsAt)

			if err != nil {
				return fmt.Errorf("parse ticket event start time: %w", err)
			}

			description := fmt.Sprintf("%s - %s", startsAt.Format("2 Jan 2006"), ticket.AttendeeName)

			options = append(options, ziph.MenuOption{
				ID:          "ticket:" + strconv.FormatInt(ticket.ID, 10),
				Label:       fmt.Sprintf("%.24s", ticket.EventName),
				Description: fmt.Sprintf("%.72s", description),
			})
		}

		reply.Text = "Your latest 10 tickets. Select a ticket to see its full details."
		reply.Menu = &ziph.MessageMenu{Label: "Latest Tickets", Options: options}
	case strings.HasPrefix(selectionID, "ticket:"):
		reply.Text = "That ticket is no longer available. Open My Tickets to choose another."
		reply.Actions = []ziph.MessageAction{
			{ID: "tickets", Label: "My Tickets"},
			{ID: "menu", Label: "Main Menu"},
		}

		id, err := strconv.ParseInt(strings.TrimPrefix(selectionID, "ticket:"), 10, 64)

		if err != nil {
			break
		}

		ticket, err := queries.GetRegistration(ctx, sqlc.GetRegistrationParams{
			ID: id, Phone: message.SenderPhone,
		})

		if errors.Is(err, sql.ErrNoRows) {
			break
		}

		if err != nil {
			return fmt.Errorf("get registration: %w", err)
		}
		// CREATE TABLE sessions (
		//   phone TEXT PRIMARY KEY,
		//   state TEXT NOT NULL,
		//   data TEXT NOT NULL DEFAULT '{}',
		//   updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		// );
		startsAt, err := time.Parse(time.RFC3339, ticket.StartsAt)

		if err != nil {
			return fmt.Errorf("parse ticket event start time: %w", err)
		}

		price := "Free"

		if ticket.Price != 0 {
			price = fmt.Sprintf("%d", ticket.Price)
		}

		png, err := qrcode.Encode(strconv.FormatInt(ticket.ID, 10), qrcode.Medium, 256)

		if err != nil {
			return fmt.Errorf("generate ticket QR: %w", err)
		}

		reply.Image = &ziph.MessageImage{
			Base64: base64.StdEncoding.EncodeToString(png),
			Caption: fmt.Sprintf("Ticket #%d\n*%s*\nDate: %s\nVenue: %s\nPrice: %s\nName: %s\n\nThis is a saved registration, not proof of payment or a reserved place.",
				ticket.ID, ticket.EventName, startsAt.Format("Mon, 2 Jan 2006 at 3:04 PM MST"), ticket.Venue, price, ticket.AttendeeName),
		}
		reply.Text = ""
	case selectionID == "help":
		reply.Text = "Choose Browse Events, select an event, and send the attendee's name. Check the details, then choose Confirm or Cancel.\n\nRegistration does not reserve a place or take payment. Capacity is the total event size, not remaining tickets.\n\nTap Main Menu to go back."
		reply.Actions = []ziph.MessageAction{
			{Type: ziph.ActionTypeReply, ID: "menu", Label: "Main Menu"},
		}
	case selectionID == "menu" || selectionID == "cancel":
		if err := queries.ClearConversation(ctx, message.SenderPhone); err != nil {
			return fmt.Errorf("clear conversation: %w", err)
		}
	default:
		if message.Selection != nil {
			break
		}

		savedConversation, err := queries.GetConversation(ctx, message.SenderPhone)

		if errors.Is(err, sql.ErrNoRows) {
			break
		}

		if err != nil {
			return fmt.Errorf("get conversation: %w", err)
		}

		if savedConversation.State == "awaiting_name" {
			name := strings.TrimSpace(message.Text)

			savedConversation, err = queries.SetConversationName(
				ctx,
				sqlc.SetConversationNameParams{
					ID:    savedConversation.ID,
					Phone: message.SenderPhone,
					Name:  &name,
				},
			)

			if errors.Is(err, sql.ErrNoRows) {
				reply.Text = "This conversation is no longer active. Return to the main menu to start again."
				break
			}

			if err != nil {
				return fmt.Errorf("save name: %w", err)
			}
		}

		conversation = &savedConversation
	}

	if conversation != nil {
		selected, err := queries.GetEvent(ctx, conversation.EventID)
		if err != nil {
			return fmt.Errorf("get event: %w", err)
		}

		startsAt, err := time.Parse(time.RFC3339, selected.StartsAt)
		if err != nil {
			return fmt.Errorf("parse event start time: %w", err)
		}

		price := "Free"
		if selected.Price != 0 {
			price = fmt.Sprintf("%d", selected.Price)
		}

		reply.Text = fmt.Sprintf("*%s*\nDate: %s\nVenue: %s\nCapacity: %d\nPrice: %s",
			selected.Name, startsAt.Format("Mon, 2 Jan 2006 at 3:04 PM MST"), selected.Venue, selected.Capacity, price)
		if conversation.State == "awaiting_name" {
			reply.Text += "\n\n*What name should appear on the ticket?*"
		} else {
			reply.Text += fmt.Sprintf("\nName: %s\n\nPlease confirm your details.", *conversation.Name)
			reply.Actions = append(reply.Actions, ziph.MessageAction{
				ID: "confirm", Label: "Confirm",
			})
		}
		reply.Actions = append(reply.Actions, ziph.MessageAction{
			ID: "cancel", Label: "Cancel",
		})
	}

	if reply.Text == "" && reply.Image == nil {
		reply.Text = "Welcome to Events"
		reply.Menu = &ziph.MessageMenu{
			Label: "View Menu",
			Options: []ziph.MenuOption{
				{ID: "browse", Label: "Browse Events"},
				{ID: "tickets", Label: "Tickets"},
				{ID: "help", Label: "Help"},
			},
		}
	}

	reply.To = message.SenderPhone
	reply.ChannelType = ziph.ChannelTypeWhatsApp
	reply.IdempotencyKey = rand.Text() // shortcut: provider deduplication only; persist reply payloads for durable retries.

	_, err := app.client.SendMessage(ctx, reply)

	return err
}

func (app *application) confirmRegistration(ctx context.Context, phone string) (sqlc.Registration, error) {
	tx, err := app.db.BeginTx(ctx, nil)
	if err != nil {
		return sqlc.Registration{}, err
	}
	defer tx.Rollback()

	queries := sqlc.New(tx)

	conversation, err := queries.GetConversation(ctx, phone)
	if err != nil {
		return sqlc.Registration{}, err
	}

	if conversation.State != "awaiting_confirmation" || conversation.Name == nil {
		return sqlc.Registration{}, sql.ErrNoRows
	}

	created, err := queries.CreateRegistration(ctx, sqlc.CreateRegistrationParams{
		Phone:   conversation.Phone,
		EventID: conversation.EventID,
		Name:    *conversation.Name,
	})
	if err != nil {
		return sqlc.Registration{}, err
	}

	registration, err := queries.ConfirmRegistration(ctx, created.ID)
	if err != nil {
		return sqlc.Registration{}, err
	}

	if err := queries.ClearConversation(ctx, phone); err != nil {
		return sqlc.Registration{}, err
	}

	if err := tx.Commit(); err != nil {
		return sqlc.Registration{}, err
	}

	return registration, nil
}
