package notification

type UseCase struct {
	repo     Repository
	renderer Renderer
}

func New(repo Repository, renderer Renderer) *UseCase {
	return &UseCase{
		repo:     repo,
		renderer: renderer,
	}
}
