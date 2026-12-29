package emails

import (
	"context"

	"github.com/resend/resend-go/v4"
)

type ResendEmailSender struct {
	client *resend.Client
}

func (s *ResendEmailSender) Send(ctx context.Context, params EmailSendParams) error {
	_, err := s.client.Emails.SendWithContext(ctx, &resend.SendEmailRequest{
		From:    "url.space <auth@mail.url.space>",
		To:      params.To,
		Html:    params.Html,
		Text:    params.Text,
		Subject: params.Subject,
		ReplyTo: "mail@url.space",
	})

	return err
}

func NewResendEmailSender(client *resend.Client) *ResendEmailSender {
	return &ResendEmailSender{
		client: client,
	}
}
