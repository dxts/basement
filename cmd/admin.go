package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"os"
	"strings"

	"github.com/cloudreve/Cloudreve/v4/application/constants"
	"github.com/cloudreve/Cloudreve/v4/application/dependency"
	"github.com/cloudreve/Cloudreve/v4/ent"
	"github.com/cloudreve/Cloudreve/v4/ent/user"
	"github.com/cloudreve/Cloudreve/v4/inventory"
	"github.com/spf13/cobra"
)

// adminGroupID is the built-in admin group seeded by the schema migration.
const adminGroupID = 1

var adminEmail string

func init() {
	rootCmd.AddCommand(adminCmd)
	adminCmd.AddCommand(adminCreateCmd)
	adminCreateCmd.Flags().StringVarP(&adminEmail, "email", "e", "", "Email address of the new admin")
	_ = adminCreateCmd.MarkFlagRequired("email")
}

var adminCmd = &cobra.Command{
	Use:   "admin",
	Short: "Administrator account management",
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

var adminCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an administrator account",
	Long:  "Create an active account in the admin group. The password is read from the first line of stdin.",
	Run: func(cmd *cobra.Command, args []string) {
		dep := dependency.NewDependency(
			dependency.WithConfigPath(confPath),
			dependency.WithProFlag(constants.IsProBool),
			dependency.WithRequiredDbVersion(constants.BackendVersion),
		)

		u, err := createAdmin(context.Background(), dep.UserClient(), adminEmail, os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Admin account %s created (user ID %d).\n", u.Email, u.ID)
	},
}

// createAdmin validates the input and inserts an active user in the admin group.
func createAdmin(ctx context.Context, users inventory.UserClient, email string, passwordIn io.Reader) (*ent.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return nil, fmt.Errorf("invalid email address %q", email)
	}

	line, err := bufio.NewReader(passwordIn).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("failed to read password from stdin: %w", err)
	}
	password := strings.TrimRight(line, "\r\n")
	if len(password) < 6 || len(password) > 128 {
		return nil, errors.New("password must be 6 to 128 characters, given on the first line of stdin")
	}

	u, err := users.Create(ctx, &inventory.NewUserArgs{
		Email:         email,
		PlainPassword: password,
		Status:        user.StatusActive,
		GroupID:       adminGroupID,
	})
	if errors.Is(err, inventory.ErrUserEmailExisted) || errors.Is(err, inventory.ErrInactiveUserExisted) {
		return nil, fmt.Errorf("a user with email %s already exists", email)
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}
