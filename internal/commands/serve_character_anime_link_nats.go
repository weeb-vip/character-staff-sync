package commands

import (
	"log"

	"github.com/spf13/cobra"
	"github.com/weeb-vip/character-staff-sync/internal/eventing"
)

// Set NATSSUBJECT to anime-db.public.anime_character_anime_link (or the
// anime-db-staging prefix) in the deployment: the config default is the
// anime_character subject.
var serveCharacterAnimeLinkNatsCmd = &cobra.Command{
	Use:   "serve-character-anime-link-nats",
	Short: "Consume anime/character link change events from NATS JetStream",
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Println("Running character anime link eventing over NATS...")

		return eventing.EventingAnimeCharacterAnimeLinkNats()
	},
}

func init() {
	rootCmd.AddCommand(serveCharacterAnimeLinkNatsCmd)
}
