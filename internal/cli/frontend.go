package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"devbox/internal/app"
	"devbox/internal/cliui"
	"devbox/internal/commanderror"
	"devbox/internal/environment"
	"devbox/internal/resource"
	"github.com/spf13/cobra"
)

// frontend owns navigation only. Operations keep using app/resource/store, and
// existing synchronous editors share its single runner and terminal ownership.
type frontend struct {
	m         menu
	cmd       *cobra.Command
	engine    engineFactory
	e         *app.Engine
	s         *resource.Service
	focusItem string
	// Keep an explicitly opened folder visible even before it has sessions.
	knownFolder          string
	sortBy               string
	sessionSnapshot      *app.InventoryReport
	sessionSnapshotErr   error
	sessionSnapshotDirty bool
}

func runFrontend(cmd *cobra.Command, engine engineFactory, resources resourceFactory, configs bool) (err error) {
	out, ok := cmd.OutOrStdout().(*os.File)
	if !interactive(cmd) || !ok || !terminal(out) || os.Getenv("TERM") == "dumb" {
		return cmd.Help()
	}
	s, err := resources(cmd)
	if err != nil {
		return err
	}
	m := newMenu(cmd)
	defer func() { err = errors.Join(err, m.Finish()) }()
	f := frontend{m: m, cmd: cmd, engine: engine, s: s}
	return f.browse(configs)
}
func (f *frontend) loadEngine() error {
	if f.e != nil {
		return nil
	}
	var err error
	f.e, err = f.engine(f.cmd)
	return err
}
func (f *frontend) action(label, description string, run func() error) cliui.Action {
	return cliui.Action{Label: label, Description: description, Run: func() (bool, error) {
		err := run()
		if err != nil {
			return false, f.m.report(err)
		}
		return false, nil
	}}
}
func (f *frontend) keyedAction(label, description, key string, run func() error) cliui.Action {
	a := f.action(label, description, run)
	a.Shortcut = key
	return a
}

func (f *frontend) browse(configs bool) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if f.sortBy == "" {
		f.sortBy = "name"
	}
	// Folder matching only chooses the initial highlight. If canonicalization
	// fails, keep other sessions and config browsing available.
	workspace, _ := environment.CanonicalWorkspace(cwd)
	initialFocus := true
	return f.m.Run(func() (cliui.Screen, error) {
		page := cliui.Screen{Title: "Sessions", Back: "Exit", OnTab: func() (bool, error) { configs = !configs; return false, nil }, FocusItem: f.focusItem}
		f.focusItem = ""
		if configs {
			page.Title = "Configs"
			page.Collection = &cliui.Collection{Title: "Configs", Empty: "No configs yet."}
			entries, err := f.s.ListConfigs()
			if err != nil {
				f.m.Notice("Config inventory unavailable: " + displayCell(err.Error()))
			}
			local, err := resource.DiscoverConfigs(cwd)
			if err != nil {
				f.m.Notice("Local config discovery unavailable: " + displayCell(err.Error()))
			}
			for _, group := range []struct {
				label   string
				entries []resource.ConfigEntry
			}{{"Local", local}, {"Named", entries}} {
				for _, entry := range group.entries {
					item := cliui.Item{Key: group.label + ":" + entry.Path, Label: entry.Name, Description: entry.Harness,
						Fields:  []cliui.Field{{Label: "Location", Value: group.label}, {Label: "Directory", Value: entry.Path}, {Label: "Harness", Value: entry.Harness}},
						Actions: []cliui.Action{f.action("Edit config", "Edit this config's settings and optional files", func() error { return f.editConfig(entry.Name) })},
						Open:    func() error { return f.m.report(f.editConfig(entry.Name)) }}
					if entry.Error != "" {
						item.Fields = append(item.Fields, cliui.Field{Label: "Error", Value: entry.Error, Warning: true})
					}
					page.Collection.Items = append(page.Collection.Items, item)
				}
			}
			create := f.action("Create config", "", f.createConfig)
			create.Shortcut = "n"
			create.Group = "Create"
			page.Actions = append(page.Actions, create)
			page.Actions = append(page.Actions, actionGroup("Navigate", f.action("Edit a directory by path", "", func() error {
				path, ok, err := f.m.Text(cliui.TextRequest{Prompt: "Config name or directory: "})
				if err != nil || !ok {
					return err
				}
				return f.editConfig(path)
			}))...)
		} else {
			report, err := f.sessionReport()
			if err != nil {
				f.m.Notice("Inventory unavailable: " + displayCell(err.Error()))
			}
			page.Collection = f.sessionCollection(report, f.sortBy)
			if initialFocus && page.FocusItem == "" {
				page.FocusItem = initialSessionInFolder(page.Collection, workspace)
			}
			initialFocus = false
			if err != nil {
				page.Collection.Empty = "Session inventory unavailable."
			}
			for workspace, issue := range report.DefaultErrors {
				f.m.Notice(displayCell(workspace) + ": " + displayCell(issue))
			}
			create := f.action("Create session", "", f.createSession)
			create.Shortcut = "n"
			create.Group = "Create"
			all := f.action("All-session operations", "Status, recreate, networks and filtered deletion", f.allSessions)
			all.Shortcut = "a"
			page.Actions = append(page.Actions, create)
			page.Actions = append(page.Actions, actionGroup("Navigate", all, f.action("Open folder by path", "", func() error {
				folder, ok, err := f.m.Text(cliui.TextRequest{Prompt: "Workspace folder: "})
				if err != nil || !ok {
					return err
				}
				return f.folder(folder)
			}), f.action("Sort sessions", f.sortBy, func() error {
				values := []string{"name", "last-active"}
				i, err := f.m.Select("Sort sessions within folders", []string{"Name", "Last active"}, "Back")
				if err == nil && i >= 0 {
					f.sortBy = values[i]
				}
				return err
			}))...)
		}
		refresh := f.action("Refresh", "Reload the current inventory", func() error { f.invalidateSessions(); return nil })
		refresh.Shortcut = "r"
		page.Actions = append(page.Actions, actionGroup("Manage", refresh, f.action("Help and shell integration", "Commands, version and completion scripts", f.help))...)
		browserActions := page.Actions
		page.Actions = append(page.Actions, cliui.Action{Label: "Browser actions", Shortcut: "b", Run: func() (bool, error) {
			choice, err := f.m.Choose(cliui.Screen{Title: "Browser actions", Back: "Back", Actions: browserActions})
			if err != nil || choice < 0 {
				return false, err
			}
			return browserActions[choice].Run()
		}})
		return page, nil
	})
}
func initialSessionInFolder(collection *cliui.Collection, folder string) string {
	for i, item := range collection.Items {
		if !item.Folder || item.Key != folder {
			continue
		}
		first := ""
		for _, session := range collection.Items[i+1:] {
			if session.Depth != 1 {
				break
			}
			if session.Selected {
				return session.Key
			}
			if first == "" {
				first = session.Key
			}
		}
		return first
	}
	return ""
}

func sessionChangeLabel(v app.View) string {
	if v.Error != "" || v.ConfigError != "" || v.Pending != nil {
		return ""
	}
	switch v.Desired {
	case environment.RuntimeSync:
		return "Update pending"
	case environment.Recreate, environment.RebuildAndRecreate:
		return statusChange(v)
	default:
		return ""
	}
}

func sessionChangeFields(v app.View) []cliui.Field {
	if v.ConfigError != "" {
		return []cliui.Field{{Label: "Config error", Value: v.ConfigError, Warning: true}}
	}
	label := sessionChangeLabel(v)
	if label == "" {
		return nil
	}
	fields := []cliui.Field{{Label: "Changes", Value: "↻ " + label, Attention: true}}
	if len(v.PendingInputChanges) > 0 {
		reason := v.PendingInputChanges[0].String()
		if len(v.PendingInputChanges) > 1 {
			reason += fmt.Sprintf(" (+%d more in Status)", len(v.PendingInputChanges)-1)
		}
		fields = append(fields, cliui.Field{Label: "Reason", Value: reason})
	}
	return fields
}

func sessionFields(v app.View) []cliui.Field {
	fields := append(sessionChangeFields(v), cliui.Field{Label: "Folder", Value: v.Workspace}, cliui.Field{Label: "Last active", Value: activityAge(v.LastActivity, time.Now())})
	if v.Pending != nil {
		fields = append(fields, cliui.Field{Label: "Transfer", Value: "Pending — use Copy or move", Warning: true})
	}
	if v.Error != "" {
		fields = append(fields, cliui.Field{Label: "Error", Value: v.Error, Warning: true})
	}
	return fields
}

func (f *frontend) sessionCollection(report app.InventoryReport, sortBy string) *cliui.Collection {
	collection := &cliui.Collection{Title: "Sessions", Empty: "No sessions yet."}
	groups := map[string][]app.View{}
	if f.knownFolder != "" {
		groups[f.knownFolder] = nil
	}
	var ungrouped []app.View
	for _, v := range report.Sessions {
		if v.Workspace == "" {
			ungrouped = append(ungrouped, v)
			continue
		}
		groups[v.Workspace] = append(groups[v.Workspace], v)
	}
	folders := make([]string, 0, len(groups))
	for folder := range groups {
		folders = append(folders, folder)
	}
	sort.Strings(folders)
	labels := folderListLabels(folders)
	item := func(v app.View, depth int) cliui.Item {
		label := v.LocalName
		if label == "" {
			label = v.Target
		}
		state := strings.TrimRight(containerState(v), "!*")
		if v.Pending != nil {
			state = "transfer pending"
		}
		if v.Error != "" {
			state = "error"
		}
		return cliui.Item{Key: sessionItemKey(v), Label: label, Description: v.Workspace + " " + v.Harness, Depth: depth,
			Status: state, Activity: activityAge(v.LastActivity, time.Now()), Selected: v.Default, PendingChanges: sessionChangeLabel(v) != "", Fields: sessionFields(v),
			Summary: sessionSummary(v), Actions: f.sessionActions(v),
			Open: func() error { return f.m.report(f.session(v)) }}
	}
	for _, v := range ungrouped {
		collection.Items = append(collection.Items, item(v, 0))
	}
	for _, folder := range folders {
		rows := groups[folder]
		sortViews(rows, sortBy)
		selected, hasDefault := "None", false
		for _, v := range rows {
			if v.Default {
				selected, hasDefault = v.LocalName, true
			}
		}
		fields := []cliui.Field{{Label: "Default", Value: selected}, {Label: "Sessions", Value: fmt.Sprint(len(rows))}}
		if issue := report.DefaultErrors[folder]; issue != "" {
			fields = append(fields, cliui.Field{Label: "Error", Value: issue, Warning: true})
		}
		collection.Items = append(collection.Items, cliui.Item{Key: folder, Label: folder, ListLabel: labels[folder], Folder: true, Fields: fields,
			Actions: f.folderActions(folder, hasDefault || report.DefaultErrors[folder] != ""),
			Open:    func() error { return f.m.report(f.folder(folder)) }})
		for _, v := range rows {
			collection.Items = append(collection.Items, item(v, 1))
		}
	}
	for _, v := range report.UnmatchedContainers {
		collection.Items = append(collection.Items, item(v, 0))
	}
	return collection
}

// folderListLabels uses whole path components across the complete inventory so
// filtering cannot change labels. Absolute paths remain available when one
// workspace is itself a suffix of another, such as /app and /work/app.
func folderListLabels(folders []string) map[string]string {
	counts := make(map[string]int)
	for _, folder := range folders {
		for suffix := folder; suffix != ""; {
			counts[suffix]++
			_, suffix, _ = strings.Cut(suffix, "/")
		}
	}
	labels := make(map[string]string, len(folders))
	for _, folder := range folders {
		for suffix := folder; suffix != ""; {
			if counts[suffix] != 1 {
				break
			}
			labels[folder] = suffix
			_, suffix, _ = strings.Cut(suffix, "/")
		}
	}
	return labels
}

func (f *frontend) session(v app.View) error {
	if err := f.loadEngine(); err != nil {
		return err
	}
	return f.m.Run(func() (cliui.Screen, error) {
		var navigation *cliui.Navigation
		report, err := f.sessionReport()
		if err != nil {
			f.m.Notice("Could not refresh session status: " + displayCell(err.Error()))
		}
		if report.Sessions != nil {
			navigation = &cliui.Navigation{Collection: *f.sessionCollection(report, f.sortBy), Key: sessionItemKey(v)}
			found := false
			for _, row := range append(report.Sessions, report.UnmatchedContainers...) {
				if sessionItemKey(row) == sessionItemKey(v) {
					v = row
					found = true
					break
				}
			}
			if !found {
				return cliui.Screen{}, fmt.Errorf("session %s no longer exists; refresh the browser", v.Target)
			}
		}
		return f.sessionScreen(v, navigation), nil
	})
}

func sessionItemKey(v app.View) string {
	if v.SessionID != "" {
		return v.SessionID
	}
	if id, ok := environment.SessionIDFromName(v.Target); ok {
		return id
	}
	if v.ContainerID != "" {
		return "container:" + v.ContainerID
	}
	return v.Target
}

func (f *frontend) sessionActions(v app.View) []cliui.Action {
	// Actions retain the identity shown by this snapshot. Display-name changes
	// cannot redirect a pending form or attachment to another session.
	target := v.Target
	if v.SessionID != "" {
		target = v.SessionID
	}
	run := func(title string, op func(context.Context) error) func() error {
		return func() error { return f.foreground(title, op) }
	}
	var actions []cliui.Action
	addGroup := func(label string, entries ...cliui.Action) {
		for _, entry := range entries {
			entry.Group = label
			actions = append(actions, entry)
		}
	}
	addGroup("Use",
		f.keyedAction("Continue", "Resume the harness conversation", "c", run("Continue", func(ctx context.Context) error {
			_, err := f.e.Open(ctx, app.OpenRequest{Target: target, Continue: true})
			return err
		})),
		f.keyedAction("Open", "Launch the recorded harness", "o", run("Open", func(ctx context.Context) error {
			_, err := f.e.Open(ctx, app.OpenRequest{Target: target})
			return err
		})),
		f.action("Open with options", "Continuation and one-off harness arguments", func() error { return f.openWithOptions(target) }),
		f.keyedAction("Shell", "Attach to the configured shell", "s", run("Shell", func(ctx context.Context) error { return f.e.Exec(ctx, target, "", nil, true) })),
		f.keyedAction("Exec", "Run a command with exact arguments", "e", func() error { return f.exec(target) }),
		f.action("SSH", "Share an authenticated SSH connection", func() error { return f.ssh(target) }),
	)
	addGroup("Inspect",
		f.keyedAction("Status", "Live state, active commands and pending changes", "i", func() error { return f.status(target) }),
		f.keyedAction("Logs", "Choose Docker log tail and follow options", "l", func() error { return f.logs(target) }),
		f.action("Networks", "Inspect networks and manage secondary attachments", func() error { return f.networks(target) }),
	)
	addGroup("Container",
		f.action("Start", "Keep running until explicitly stopped", run("Start", func(ctx context.Context) error { _, err := f.e.Start(ctx, target, ""); return err })),
		f.action("Stop", "Stop the container and clear keep-running intent; choose Force in the form", func() error { return f.stop(target) }),
		f.keyedAction("Recreate", "Apply current config; replace runtime only as needed", "r", func() error { return f.recreate(target) }),
	)
	addGroup("Manage",
		f.action("Selected configs", "Edit selected config references and their order: "+sourceSummary(v.Sources), func() error { return f.editSession(target) }),
		f.defaultAction(v),
		cliui.Action{Label: "Copy or move", Description: "Destination, name, preview and explicit transfer", Run: func() (bool, error) {
			moved, err := f.transfer(target)
			if err != nil {
				return false, f.m.report(err)
			}
			return moved, nil
		}},
		cliui.Action{Label: "Rename session", Description: "Change the session label without changing its container", Run: func() (bool, error) {
			renamed, err := f.rename(target)
			if err != nil {
				return false, f.m.report(err)
			}
			return renamed, nil
		}},
		f.action("Change workspace", "Save a new folder reference; recreate explicitly to apply it", func() error {
			path, ok, err := f.m.Text(cliui.TextRequest{Prompt: "New workspace (a matching old-folder default will be cleared): ", Initial: v.Workspace, Validate: func(path string) error { _, err := environment.CanonicalWorkspace(path); return err }})
			if err != nil || !ok {
				return err
			}
			r, err := f.e.SetWorkspace(f.m.Context, target, "", path)
			f.invalidateSessions()
			if err == nil {
				f.m.Receipt("Workspace saved. Recreate explicitly to apply it.\n" + stepsText(scopedSteps(f.cmd, []commanderror.Step{commanderror.Next("Apply workspace", "recreate", r.PublicName())}, f.s.Home)))
			}
			return err
		}),
		cliui.Action{Label: "Delete", Description: "Container first; saved data/history separately", Danger: true, Run: func() (bool, error) {
			options := app.DeleteOptions{Selection: app.Selection{Targets: []string{target}}, Scope: app.DeleteContainer}
			if v.Uncommitted {
				// There is no recorded container to delete. Show the applicable
				// data scope in the form; it still requires confirmation.
				options.Scope = app.DeleteSession
				options.Selection = app.Selection{IncompleteDirs: []string{v.Target}}
			} else if v.SessionID == "" {
				options.Selection = app.Selection{ContainerNames: []string{v.ContainerName}}
			}
			if err := f.deleteWithOptions(options); err != nil {
				return false, f.m.report(err)
			}
			if v.Uncommitted {
				directory, err := f.e.Store.InspectIncompleteDirectory(f.m.Context, v.Target)
				return directory == nil && err == nil, err
			}
			if v.SessionID == "" {
				_, exists, err := f.e.Docker.InspectID(f.m.Context, v.ContainerID)
				return !exists && err == nil, err
			}
			_, err := f.e.Store.Read(f.m.Context, v.SessionID)
			return os.IsNotExist(err), nil
		}},
	)
	return actions
}

func sessionSummary(v app.View) []cliui.Field {
	return []cliui.Field{{Label: "Harness", Value: v.Harness}, {Label: "Container", Value: strings.TrimRight(containerState(v), "!*"), Status: true}, {Label: "Lifetime", Value: lifetimeState(v)}}
}

func (f *frontend) sessionScreen(v app.View, navigation *cliui.Navigation) cliui.Screen {
	label := v.LocalName
	if label == "" {
		label = v.Target
	}
	return cliui.Screen{Title: displayCell(label), Back: "Back", Actions: f.sessionActions(v), Summary: sessionSummary(v), Fields: sessionFields(v), Navigation: navigation}
}

func (f *frontend) foreground(title string, operation func(context.Context) error) error {
	if err := f.m.Pause(); err != nil {
		return err
	}
	if err := f.m.Context.Err(); err != nil {
		return err
	}
	ctx, done := operationContext(f.m.Context)
	fmt.Fprintln(f.cmd.OutOrStdout(), "\n"+title)
	err := func() error {
		defer done()
		if input, ok := f.cmd.InOrStdin().(*os.File); ok && terminal(input) {
			return preserveTerminal(input, func() error { return operation(ctx) })
		}
		return operation(ctx)
	}()
	if err != nil {
		RenderError(f.cmd, err)
	}
	if f.m.Context.Err() != nil {
		return f.m.Context.Err()
	}
	reviewErr := f.m.ReviewOutput()
	if f.e != nil && f.m.Context.Err() == nil {
		if _, refreshErr := f.refreshSessions(app.StatusOptions{}); refreshErr != nil {
			f.m.Notice("Could not refresh session state. Displayed inventory may be stale: " + displayCell(refreshErr.Error()))
		}
	}
	return errors.Join(err, reviewErr)
}
func (f *frontend) jsonView(title string, value any) error {
	return f.m.View(title, func(out io.Writer) error {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	})
}
func (f *frontend) status(target string) error {
	if err := f.loadEngine(); err != nil {
		return err
	}
	if target == "" {
		report, err := f.refreshSessions(app.StatusOptions{Images: true})
		for _, view := range report.Sessions {
			f.m.warnings(view.Warnings)
		}
		if err != nil {
			return err
		}
		page := f.statusOverviewScreen(report)
		return f.m.Run(func() (cliui.Screen, error) { return page, nil })
	}
	details, err := f.e.Status(f.m.Context, target, "")
	f.m.warnings(details.Warnings)
	if err != nil {
		return err
	}
	page := statusDetailsScreen(details, statusRecreateSteps(f.cmd, details.View, f.s.Home))
	return f.m.Run(func() (cliui.Screen, error) { return page, nil })
}
func (f *frontend) editSession(name string) error {
	if err := f.loadEngine(); err != nil {
		return err
	}
	record, err := f.e.Locate(f.m.Context, name, "")
	if err != nil {
		return err
	}
	saved, err := sourceChainMenu(f.m, f.e, record, "Back")
	if saved {
		f.invalidateSessions()
		public := record.PublicName()
		if latest, readErr := f.e.Store.Read(f.m.Context, record.ID); readErr == nil {
			public = latest.PublicName()
		}
		f.m.Notice("Selected configs saved. Check status before applying container changes.")
		f.m.Receipt("Selected configs saved; container changes may still be pending.\n" + stepsText(scopedSteps(f.cmd, []commanderror.Step{commanderror.Next("Review pending changes", "status", public)}, f.s.Home)))
	}
	return err
}
func (f *frontend) defaultAction(v app.View) cliui.Action {
	label := "Make folder default"
	if v.Default {
		label = "Clear folder default"
	}
	description := "Use this session for commands targeting its folder without a name"
	if v.Default {
		description = "Clear this folder's saved default selection"
	}
	a := f.action(label, description, func() error {
		if v.Default {
			return f.clearDefault(v.Workspace)
		}
		if id, ok := environment.SessionIDFromName(v.Target); ok && id != v.SessionID {
			return fmt.Errorf("session identity changed; select it again")
		}
		record, err := f.e.Store.Read(f.m.Context, v.SessionID)
		if err != nil {
			return err
		}
		if record.ID != v.SessionID {
			return fmt.Errorf("session identity changed; select it again")
		}
		record.Settings.Workspace = v.Workspace // require the folder shown by the snapshot
		err = f.e.SetDefault(f.m.Context, record)
		f.invalidateSessions()
		if err == nil {
			f.m.Receipt("Default session for " + displayCell(v.Workspace) + ": " + displayCell(v.LocalName))
		}
		return err
	})
	a.Hidden = v.SessionID == ""
	return a
}

func (f *frontend) clearDefault(folder string) error {
	workspace, err := f.e.ClearDefault(f.m.Context, folder)
	f.invalidateSessions()
	if err == nil {
		f.m.Receipt("Cleared default session for " + displayCell(workspace) + ".")
	}
	return err
}

func (f *frontend) folder(folder string) error {
	if err := f.loadEngine(); err != nil {
		return err
	}
	workspace, err := environment.CanonicalWorkspace(folder)
	if err != nil {
		return err
	}
	f.knownFolder = workspace
	return f.m.Run(func() (cliui.Screen, error) {
		report, err := f.sessionReport()
		if err != nil {
			f.m.Notice("Could not refresh session status: " + displayCell(err.Error()))
		}
		// A saved default can outlive its last session and be absent from inventory.
		// Keep its explicit repair action available in an otherwise empty folder.
		selected, defaultErr := f.e.Store.ReadDefault(f.m.Context, workspace)
		name := "None"
		if selected != nil {
			name = selected.ID
		}
		count := 0
		var navigation *cliui.Navigation
		if report.Sessions != nil {
			navigation = &cliui.Navigation{Collection: *f.sessionCollection(report, f.sortBy), Key: workspace}
			for _, v := range report.Sessions {
				if v.Workspace == workspace {
					count++
					if v.Default {
						name = v.LocalName
					}
				}
			}
		}
		fields := []cliui.Field{{Label: "Default", Value: name}, {Label: "Sessions", Value: fmt.Sprint(count)}}
		if defaultErr != nil {
			fields = append(fields, cliui.Field{Label: "Error", Value: defaultErr.Error(), Warning: true})
		}
		return cliui.Screen{Title: displayCell(workspace), Back: "Back", Fields: fields, Navigation: navigation, Actions: f.folderActions(workspace, selected != nil || defaultErr != nil)}, nil
	})
}
func (f *frontend) folderActions(workspace string, hasDefault bool) []cliui.Action {
	clear := f.action("Clear folder default", "Clear this folder's saved default selection", func() error { return f.clearDefault(workspace) })
	clear.Hidden = !hasDefault
	return []cliui.Action{f.action("Create session here", "Create a stopped session in this folder", func() error { return f.createSessionIn(workspace) }), clear}
}

func (f *frontend) createConfig() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	_, result, created, err := createConfig(f.m, f.s, "", cwd, home)
	if created || len(result.Created) > 0 {
		f.invalidateSessions()
	}
	if err != nil {
		for _, path := range result.Created {
			f.m.Notice("Created " + displayCell(path))
		}
		return err
	}
	if created {
		f.m.Notice("Created " + displayCell(filepath.Dir(result.Path)))
	}
	for _, warning := range result.Warnings {
		f.m.Notice("Warning: " + displayCell(warning))
	}
	return nil
}
func (f *frontend) editConfig(ref string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	owner, err := f.s.ConfigDirectory(ref, cwd, home)
	if err != nil {
		return err
	}
	changed := false
	err = configMenu(f.m, f.s, owner, &changed, "Back")
	if changed {
		f.invalidateSessions()
		f.m.Receipt(configSaveReceipt(f.cmd, f.s.Home, owner.Name))
	}
	return err
}
func (f *frontend) createSession() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	return f.createSessionIn(cwd)
}

func (f *frontend) createSessionIn(folder string) error {
	return f.createSessionFromDraft(sessionCreationDraft{workspace: folder})
}

func (f *frontend) createSessionFromDraft(draft sessionCreationDraft) error {
	if err := f.loadEngine(); err != nil {
		return err
	}
	workspace, err := environment.CanonicalWorkspace(draft.workspace)
	if err != nil {
		return err
	}
	picker, err := newSourcePicker(f.m, f.s.Home, workspace)
	if err != nil {
		return err
	}
	var result app.CreationResult
	draft.workspace = workspace
	draft, proceed, err := sessionCreationMenu(picker, f.e, draft, func(draft sessionCreationDraft) (bool, error) {
		err := f.foreground("Create session", func(ctx context.Context) error {
			var err error
			result, err = f.e.Create(ctx, app.CreateRequest{Workspace: draft.workspace, LocalName: draft.name, Sources: draft.sources, MakeDefault: draft.makeDefault})
			return err
		})
		if err == nil {
			return true, nil
		}
		if f.m.Context.Err() != nil {
			return false, f.m.Context.Err()
		}
		if result.Saved {
			f.m.Notice("Session created. Use its menu to finish the reported steps.")
			return true, nil
		}
		return false, f.m.report(err)
	})
	if err != nil || !proceed {
		// A cancelled session draft may still have saved a config.
		f.invalidateSessions()
		return err
	}
	// Return to the saved session without launching its harness.
	f.focusItem = result.SessionID
	return f.session(app.View{Target: result.Session, SessionID: result.SessionID, LocalName: draft.name, Workspace: draft.workspace})
}
func (f *frontend) help() error {
	actions := []cliui.Action{f.action("Command reference", Version, func() error {
		return f.m.View("Commands", func(out io.Writer) error { _, err := io.WriteString(out, f.cmd.Root().UsageString()); return err })
	})}
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		shell := shell
		actions = append(actions, f.action("Completion · "+shell, "Print the script in the normal terminal", func() error {
			return f.foreground("Completion script", func(context.Context) error {
				root := f.cmd.Root()
				return writeCompletionScript(root, f.cmd.OutOrStdout(), shell, !root.CompletionOptions.DisableDescriptions)
			})
		}))
	}
	return f.m.Run(func() (cliui.Screen, error) {
		return cliui.Screen{Title: "Help and shell integration", Back: "Back", Actions: actions}, nil
	})
}
