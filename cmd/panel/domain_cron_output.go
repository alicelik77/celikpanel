package main

import "regexp"

// The script of a site's task on the server (/etc/celikpanel-cron/<site>.d/
// <n>.sh): the shell puts it in front of its own error lines, "<script>: 3:
// " (dash) or "<script>: line 3: " (bash). The same reading as the screen's
// taskOutputFor (web/src/lib/siteTasks.ts).
var (
	taskScriptPrefix = regexp.MustCompile(`/etc/celikpanel-cron/[^\s:]+\.sh: (?:line )?\d+: `)
	taskScriptPath   = regexp.MustCompile(`/etc/celikpanel-cron/\S+`)
)

// taskOutputWithoutScriptPath is a task's last lines for a customer or a
// reseller: the script's prefix goes and any other mention of a file under
// /etc/celikpanel-cron reads "…". The task's own words stay.
func taskOutputWithoutScriptPath(lines []string) []string {
	if lines == nil {
		return nil
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = taskScriptPath.ReplaceAllString(taskScriptPrefix.ReplaceAllString(line, ""), "…")
	}
	return out
}
