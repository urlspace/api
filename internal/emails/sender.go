package emails

type EmailSendParams struct {
	To      []string
	Html    string
	Text    string
	Subject string
}
