package commands

import (
	"log"

	"github.com/spf13/cobra"
	"github.com/weeb-vip/character-staff-sync/internal/eventing"
)

// Set NATSSUBJECT to anime-db.public.work_character_link (or the
// anime-db-staging prefix) in the deployment: the config default is the
// anime_character subject.
var serveWorkCharacterLinkNatsCmd = &cobra.Command{
	Use:   "serve-work-character-link-nats",
	Short: "Consume work/character link change events from NATS JetStream",
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Println("Running work character link eventing over NATS...")

		return eventing.EventingWorkCharacterLinkNats()
	},
}

func init() {
	rootCmd.AddCommand(serveWorkCharacterLinkNatsCmd)
}
