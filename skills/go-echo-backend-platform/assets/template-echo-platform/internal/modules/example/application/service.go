package application

import (
	"context"

	"example.com/yourorg/yourservice/internal/modules/example/domain"
	"example.com/yourorg/yourservice/internal/shared/auth"
)

type Service struct {
	repo  WidgetRepository
	ids   IDGenerator
	clock Clock
}

type CreateWidgetInput struct {
	Name string `json:"name"`
}

func NewService(repo WidgetRepository, ids IDGenerator, clock Clock) *Service {
	return &Service{
		repo:  repo,
		ids:   ids,
		clock: clock,
	}
}

func (s *Service) ListWidgets(ctx context.Context) ([]domain.Widget, error) {
	return s.repo.List(ctx)
}

func (s *Service) CreateWidget(ctx context.Context, input CreateWidgetInput) (domain.Widget, error) {
	subject, ok := auth.SubjectFromContext(ctx)
	if !ok || !subject.Authenticated {
		return domain.Widget{}, ErrUnauthorized
	}
	if !CanCreateWidget(subject) {
		return domain.Widget{}, ErrForbidden
	}

	id, err := s.ids.New()
	if err != nil {
		return domain.Widget{}, err
	}

	widget, err := domain.NewWidget(id, input.Name, s.clock.Now())
	if err != nil {
		return domain.Widget{}, err
	}

	if err := s.repo.Create(ctx, widget); err != nil {
		return domain.Widget{}, err
	}

	return widget, nil
}
