package main

// PublicAPI is the complete, supported surface exposed to the Wails renderer.
// The App still contains older lab methods for the checkpointed research, but
// they are deliberately not registered as frontend bindings.
type PublicAPI struct {
	app *App
}

func NewPublicAPI(a *App) *PublicAPI { return &PublicAPI{app: a} }

func (p *PublicAPI) State() string { return p.app.State() }
func (p *PublicAPI) Connect(profile Profile, password, approved string) (string, error) {
	return p.app.Connect(profile, password, approved)
}
func (p *PublicAPI) Disconnect()                            { p.app.Disconnect() }
func (p *PublicAPI) Scan() error                            { return p.app.Scan() }
func (p *PublicAPI) Stop()                                  { p.app.Stop() }
func (p *PublicAPI) Decide(id, choice string) error         { return p.app.Decide(id, choice) }
func (p *PublicAPI) Doctor(id string) (DoctorReport, error) { return p.app.Doctor(id) }
func (p *PublicAPI) Example(id string) (string, error)      { return p.app.Example(id) }
func (p *PublicAPI) OpenWorkspace(id, dir, name string) (string, error) {
	return p.app.OpenWorkspace(id, dir, name)
}
func (p *PublicAPI) DropProject(id, project, dir string) (*Preview, error) {
	return p.app.DropProject(id, project, dir)
}
func (p *PublicAPI) PickProject(id, project string) (*Preview, error) {
	return p.app.PickProject(id, project)
}
func (p *PublicAPI) BindFolder(token, parent string, upload bool) error {
	return p.app.BindFolder(token, parent, upload)
}
func (p *PublicAPI) DeleteLocal(id, pid, thread string) error {
	return p.app.DeleteLocal(id, pid, thread)
}
func (p *PublicAPI) FolderName(dir string) (string, error)  { return p.app.FolderName(dir) }
func (p *PublicAPI) Tree(id, pid string) (LocalTree, error) { return p.app.Tree(id, pid) }
func (p *PublicAPI) ReadLocal(id, pid, name string) (LocalFile, error) {
	return p.app.ReadLocal(id, pid, name)
}
func (p *PublicAPI) ReviewLocal(id, pid, name, op, expected, body string) (*EditReview, error) {
	return p.app.ReviewLocal(id, pid, name, op, expected, body)
}
func (p *PublicAPI) ApplyLocal(id, pid, token string, approved bool) (string, error) {
	return p.app.ApplyLocal(id, pid, token, approved)
}
func (p *PublicAPI) ScanBridge(id, pid string) (*BridgePlan, error) {
	return p.app.ScanBridge(id, pid)
}
func (p *PublicAPI) FileDiff(id, pid, token, name string) (string, error) {
	return p.app.FileDiff(id, pid, token, name)
}
func (p *PublicAPI) ApplyBridge(id, pid, token, pull string) (string, error) {
	return p.app.ApplyBridge(id, pid, token, pull)
}
func (p *PublicAPI) PlanProfile(id, pid string, r RunProfile) (ExecutionPlan, error) {
	return p.app.PlanProfile(id, pid, r)
}
func (p *PublicAPI) SaveProfile(id, pid string, r RunProfile, def bool) (string, error) {
	return p.app.SaveProfile(id, pid, r, def)
}
func (p *PublicAPI) DeleteProfile(id, pid, rid string) error {
	return p.app.DeleteProfile(id, pid, rid)
}
func (p *PublicAPI) RunSaved(id, pid, rid string) (*Report, error) {
	return p.app.RunSaved(id, pid, rid)
}
func (p *PublicAPI) RunDraft(id, pid string, r RunProfile) (*Report, error) {
	return p.app.RunDraft(id, pid, r)
}
func (p *PublicAPI) SaveVerified(id, pid string) error { return p.app.SaveVerified(id, pid) }
func (p *PublicAPI) ArtifactFile(id, pid, name string, pull, approved bool) (ArtifactPreview, error) {
	return p.app.ArtifactFile(id, pid, name, pull, approved)
}
func (p *PublicAPI) External(id, pid, rel, kind string, approved bool) error {
	return p.app.External(id, pid, rel, kind, approved)
}
func (p *PublicAPI) ChooseIDE(kind string) (string, error) { return p.app.ChooseIDE(kind) }
func (p *PublicAPI) SavePrivacy(privacy Privacy) error     { return p.app.SavePrivacy(privacy) }
func (p *PublicAPI) SaveAI(model Model, privacy Privacy, key string, remove bool) error {
	return p.app.SaveAI(model, privacy, key, remove)
}
func (p *PublicAPI) TestModel() (string, error)               { return p.app.TestModel() }
func (p *PublicAPI) AssistOnce(prompt string) (string, error) { return p.app.AssistOnce(prompt) }
