package app

import (
	"context"
	"fmt"

	"github.com/spikenardco/seedbed/internal/database/sqlc"
	"github.com/spikenardco/ziph-go"
)

func (app *application) reply(ctx context.Context, event ziph.MessageReceivedEvent) error {
	_ = event.Message

	_ = sqlc.New(app.db)

	switch {
	case true:
		fmt.Println("a separate case")
	default:
		fmt.Println("the default case")
	}

	return nil
}
