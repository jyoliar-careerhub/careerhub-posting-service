package main

import (
	"context"

	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/app"
)

func main() {
	app.Run(context.Background())
}
