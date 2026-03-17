package accounts_service

import (
	"context"
	"log"
	"strings"
	"time"

	pb "bitbucket.org/assguard-securities/accounts_service/proto"
	"github.com/Nerzal/gocloak/v13"
	"github.com/google/uuid"
	"github.com/pkg/errors"

	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	KeyCloakURI     = "http://localhost:8080"
	AppClientID     = "bleed_acccounts_service_dev"
	AppClientSecret = "7GeTurTX97ArT5MgLQrZD35aOlyt9mZZ"
	AppRealm        = "Assguard"
)

type Service struct {
	pb.UnimplementedAccountsServiceServer
	authClient *gocloak.GoCloak
	jwt        *gocloak.JWT
	realm      string
}

func New(ctx context.Context) (pb.AccountsServiceServer, error) {
	select {
	case <-ctx.Done():
		return nil, errors.Wrap(ctx.Err(), "context cancelled")
	default:
		client := gocloak.NewClient(KeyCloakURI, func(gc *gocloak.GoCloak) {
			// Set additional options here
		})
		token, err := client.LoginClient(ctx, AppClientID, AppClientSecret, AppRealm)
		if err != nil {
			switch err.(type) {
			case *gocloak.APIError:
				log.Fatalf("Failed to login api error: %v", err)
			default:
				log.Fatalf("Failed to login: %v", err)
			}
		}

		return &Service{
			authClient: client,
			jwt:        token,
			realm:      AppRealm,
		}, nil
	}
}

func (s *Service) CreateAccount(ctx context.Context, cmd *pb.CreateAccountCmd) (*pb.AccountCreated, error) {
	select {
	case <-ctx.Done():
		return nil, errors.Wrap(ctx.Err(), "context cancelled")
	default:
		log.Println("CreateAccount", cmd)

		// Destructure Name
		name := strings.Split(cmd.Name, " ")
		if len(name) != 2 {
			return nil, errors.New("invalid name")
		}

		// Randomly generate username
		username := uuid.New().String()

		user := gocloak.User{
			FirstName:        &name[0],
			LastName:         &name[1],
			Email:            &cmd.Email,
			Username:         &username,
			Enabled:          gocloak.BoolP(false),
			CreatedTimestamp: gocloak.Int64P(time.Now().Unix()),
			// Groups:           &[]string{"Free"},
			// RequiredActions:  &[]string{"VERIFY_EMAIL"},
			// RealmRoles:       &[]string{"users"},
		}

		userID, err := s.authClient.CreateUser(ctx, s.jwt.AccessToken, s.realm, user)
		if err != nil {
			log.Fatalf("Failed to create user: %v", err)
			return nil, errors.Wrap(err, "failed to create user")
		}

		return &pb.AccountCreated{
			AccountId: userID,
		}, nil
	}
}

func (s *Service) ConfirmAccount(ctx context.Context, cmd *pb.ConfirmAccountCmd) (*pb.AccountConfirmed, error) {
	select {
	case <-ctx.Done():
		return nil, errors.Wrap(ctx.Err(), "context cancelled")
	default:
		log.Println("ConfirmAccount", cmd)

		return &pb.AccountConfirmed{
			IdToken:      "id_token",
			AccessToken:  "access_token",
			RefreshToken: "refresh_token",
			ExpiresAt:    timestamppb.New(time.Now().Add(time.Hour)),
		}, nil
	}
}

func (s *Service) DeleteAccount(ctx context.Context, cmd *pb.DeleteAccountCmd) (*pb.AccountDeleted, error) {
	select {
	case <-ctx.Done():
		return nil, errors.Wrap(ctx.Err(), "context cancelled")
	default:
		log.Println("DeleteAccount", cmd)

		return &pb.AccountDeleted{
			AccountId: cmd.AccountId,
			Success:   true,
		}, nil
	}
}

func (s *Service) UpdateAccount(ctx context.Context, cmd *pb.UpdateAccountCmd) (*pb.AccountUpdated, error) {
	select {
	case <-ctx.Done():
		return nil, errors.Wrap(ctx.Err(), "context cancelled")
	default:
		log.Println("UpdateAccount", cmd)

		return &pb.AccountUpdated{
			IdToken:       "id_token",
			AccessToken:   "access_token",
			KeyField:      cmd.KeyField,
			PreviousValue: "previous_value",
			UpdatedValue:  cmd.ValueObject,
			ExpiresAt:     timestamppb.New(time.Now().Add(time.Hour)),
		}, nil
	}
}
