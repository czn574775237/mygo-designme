package catalog

import (
	"github.com/czn574775237/mygo-designme/banner"
	"github.com/czn574775237/mygo-designme/comments"
	"github.com/czn574775237/mygo-designme/contextmenu"
	"github.com/czn574775237/mygo-designme/notifications"
	"github.com/czn574775237/mygo-designme/profilemenu"
)

// The Collaboration group: banner, comments, notifications, profile menu and
// context menu.
func init() {
	Register(Entry{Name: "banner", Title: "Banner", Category: Collaboration, Demo: banner.Demo})
	Register(Entry{Name: "comments", Title: "Comments", Category: Collaboration, Demo: comments.Demo})
	Register(Entry{Name: "notifications", Title: "Notifications", Category: Collaboration, Demo: notifications.Demo})
	Register(Entry{Name: "profile-menu", Title: "Profile menu", Category: Collaboration, Demo: profilemenu.Demo})
	Register(Entry{Name: "context-menu", Title: "Context menu", Category: Collaboration, Demo: contextmenu.Demo})
}
