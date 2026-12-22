// Command set-role sets the role of an existing account. It is needed to
// appoint the first owner; after that, use the admin page.
package main

import (
	"context"
	"flag"
	"log"
	"os"

	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"

	"github.com/nvbf/tournament-sync/services/users"
)

func main() {
	email := flag.String("email", "", "email of an existing account")
	role := flag.String("role", "", "user, admin or owner")
	flag.Parse()

	if *email == "" || !users.Role(*role).Valid() {
		flag.Usage()
		os.Exit(2)
	}

	ctx := context.Background()
	app, err := firebase.NewApp(ctx, nil, option.WithCredentialsJSON([]byte(os.Getenv("FIRESTORE_CREDENTIAL_JSON"))))
	if err != nil {
		log.Fatalf("error initializing app: %v", err)
	}

	store := users.NewStore(app)
	user, err := store.GetByEmail(ctx, *email)
	if err != nil {
		log.Fatalf("could not find account: %v", err)
	}
	if err := store.SetRole(ctx, user.UID, users.Role(*role)); err != nil {
		log.Fatalf("could not set role: %v", err)
	}
	log.Printf("%s changed from %s to %s", user.Email, user.Role, *role)
}
