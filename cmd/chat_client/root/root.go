package root

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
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

		chatID, err := cmd.Flags().GetString("chat_id")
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
			//ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Second)
			//defer cancel()

			stream, err := client.ConnectChat(cmd.Context(), &chatv1.ConnectChatRequest{
				ChatId:   chatID,
				Username: username,
			})
			if err != nil {
				return fmt.Errorf("подключиться к чату: %w", err)
			}

			out := cmd.OutOrStdout()
			errOut := cmd.ErrOrStderr()

			fmt.Fprintln(out, "Введи сообщение и нажми Enter. /exit — выход.")

			go func() {
				for {
					message, err := stream.Recv()
					if err == io.EOF {
						fmt.Fprintln(errOut, "Сервер закрыл стрим. Введи /exit для выхода.")
						return
					}
					if err != nil {
						fmt.Fprintln(errOut, "Чтение стрима:", err)
						return
					}

					fmt.Fprintf(out, "%s: %s\n", message.GetFrom(), message.GetText())
				}
			}()

			scanner := bufio.NewScanner(cmd.InOrStdin())
			for scanner.Scan() {
				text := strings.TrimSpace(scanner.Text())
				if text == "/exit" {
					return nil
				}
				if text == "" {
					continue
				}

				ctx, cancel := context.WithTimeout(cmd.Context(), 5*time.Second)
				_, err := client.SendMessage(ctx, &chatv1.SendMessageRequest{
					ChatId: chatID,
					Message: &chatv1.Message{
						From: username,
						Text: text,
					},
				})
				cancel()

				if err != nil {
					fmt.Fprintln(errOut, "Отправка:", err)
				}
			}

			return scanner.Err()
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

	connectChatCmd.Flags().StringP("chat_id", "c", "ID чата", "")
	err := connectChatCmd.MarkFlagRequired("chat_id")
	if err != nil {
		log.Fatalf("failed to mark chat_id as required")
	}

	connectChatCmd.Flags().StringP("username", "u", "Username", "")
	err = connectChatCmd.MarkFlagRequired("username")
	if err != nil {
		log.Fatalf("failed to mark username as required")
	}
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
