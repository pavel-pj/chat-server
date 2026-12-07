package root

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	chatv1 "github.com/pavel-pj/go-chat/pkg/chat_v1"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

var rootCmd = &cobra.Command{
	Use:   "chat-client",
	Short: "Клиент для чата",
}

var createChatCmd = &cobra.Command{
	Use:   "create",
	Short: "Создание чата",
	RunE: func(cmd *cobra.Command, args []string) error {
		return withChatClient(func(client chatv1.ChatV1Client) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Second)
			defer cancel()

			resp, err := client.CreateChat(ctx, &emptypb.Empty{})
			if err != nil {
				return fmt.Errorf("вызвать CreateChat: %w", err)
			}

			fmt.Fprintln(cmd.OutOrStdout(), "ID чата:", resp.GetChatId())
			return nil
		})
	},
}

var connectChatCmd = &cobra.Command{
	Use:   "connect",
	Short: "Подключение к чату",
	RunE: func(cmd *cobra.Command, args []string) error {
		chatID, err := cmd.Flags().GetString("chat")
		if err != nil {
			log.Printf("Fail to get chat-id:%s", chatID)
			return err
		}
		username, err := cmd.Flags().GetString("username")
		if err != nil {
			log.Printf("Fail to get username:%s", username)
			return err
		}

		return withChatClient(func(client chatv1.ChatV1Client) error {
			ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Second)
			defer cancel()

			stream, err := client.ConnectChat(ctx, &chatv1.ConnectChatRequest{
				ChatId:   chatID,
				Username: username,
			})
			if err != nil {
				log.Printf("Fail to connect chat")
				return err
			}

			go func() {
				for {
					message, errRecv := stream.Recv()
					if errRecv == io.EOF {
						return
					}

					if errRecv != nil {
						log.Printf("Failed to connect streat:%s", errRecv)
						return
					}

					log.Printf(message.GetText())

				}
			}()
			return nil
		})

	},
}

func Execute() {
	err := rootCmd.Execute()

	if err != nil {
		os.Exit(1)
	}

}

func init() {
	rootCmd.AddCommand(createChatCmd)
	rootCmd.AddCommand(connectChatCmd)

	//connectChatCmd.Flags().StringP
}
func withChatClient(run func(chatv1.ChatV1Client) error) error {
	conn, err := grpc.NewClient(
		"127.0.0.1:50555",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("создать gRPC-клиент: %w", err)
	}
	defer conn.Close()

	return run(chatv1.NewChatV1Client(conn))
}
