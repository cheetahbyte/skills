package docs

// DocService is what the API layer talks to.
type DocService struct {
	docs *Documents
}

func NewDocService(d *Documents) *DocService { return &DocService{docs: d} }

func (s *DocService) Get(user, id string) (Document, error) { return s.docs.Get(user, id) }

func (s *DocService) Put(user string, d Document) error { return s.docs.Put(user, d) }
