package catalog

import (
	answeractionbar "github.com/czn574775237/mygo-designme/answer-action-bar"
	"github.com/czn574775237/mygo-designme/approvalqueue"
	attachmenttray "github.com/czn574775237/mygo-designme/attachment-tray"
	"github.com/czn574775237/mygo-designme/composer"
	liveanswer "github.com/czn574775237/mygo-designme/liveanswer"
	"github.com/czn574775237/mygo-designme/parallelagents"
	"github.com/czn574775237/mygo-designme/permissiongate"
	"github.com/czn574775237/mygo-designme/planreview"
	"github.com/czn574775237/mygo-designme/reasoningtrail"
	responseversions "github.com/czn574775237/mygo-designme/response-versions"
	"github.com/czn574775237/mygo-designme/statuspill"
	terminalstream "github.com/czn574775237/mygo-designme/terminal-stream"
	"github.com/czn574775237/mygo-designme/thinking"
	"github.com/czn574775237/mygo-designme/toast"
	toaststack "github.com/czn574775237/mygo-designme/toast-stack"
	"github.com/czn574775237/mygo-designme/tokens"
)

// The first wave of the port, registered before the remaining groups.
func init() {
	add := func(name, title string, category Category, demo func(t tokens.Theme)) {
		Register(Entry{Name: name, Title: title, Category: category, Demo: demo})
	}
	add("live-answer", "Live answer", Conversation, liveanswer.GalleryDemo)
	add("composer", "Composer", Conversation, composer.Demo)
	add("answer-action-bar", "Answer action bar", Conversation, answeractionbar.GalleryDemo)
	add("response-versions", "Response versions", Conversation, responseversions.GalleryDemo)
	add("attachment-tray", "Attachment tray", Conversation, attachmenttray.GalleryDemo)

	add("thinking", "Thinking", AgentStatus, thinking.Demo)
	add("reasoning-trail", "Reasoning trail", AgentStatus, reasoningtrail.GalleryDemo)
	add("parallel-agents", "Parallel agents", AgentStatus, parallelagents.GalleryDemo)
	add("approval-queue", "Approval queue", AgentStatus, approvalqueue.GalleryDemo)
	add("toast-stack", "Toast stack", AgentStatus, toaststack.GalleryDemo)
	add("toast", "Toast", AgentStatus, toast.GalleryDemo)
	add("status-pill", "Status pill", AgentStatus, statuspill.Demo)

	add("plan-review", "Plan review", ReviewApprove, planreview.GalleryDemo)
	add("permission-gate", "Permission gate", ReviewApprove, permissiongate.GalleryDemo)

	add("terminal-stream", "Terminal stream", SourcesOutput, terminalstream.GalleryDemo)
}
