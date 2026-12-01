package template

import (
	"context"
	"fmt"
	"sync"
	"vue-golang/internal/model"
)

type TemplateStorage interface {
	GetTemplateByCode(ctx context.Context, code string) (*model.Template, error)
	GetAllTemplates(ctx context.Context) ([]*model.Template, error)
	GetTemplateByCodeAdmin(ctx context.Context, id int64) (*model.Template, error)
	GetAllTemplatesAdmin(ctx context.Context) ([]*model.Template, error)
	UpdateTemplateAdmin(ctx context.Context, id int, update model.TemplateAdmin) error
	CreateTemplateAdmin(ctx context.Context, res model.TemplateAdmin) error
	GetAllTemplatesForCache(ctx context.Context) ([]*model.Template, error)
}

type TemplateService struct {
	storage TemplateStorage

	templates []*model.Template
	byCode    map[string]*model.Template
	//loaded    bool

	mu sync.RWMutex
}

func NewTemplateService(storage TemplateStorage) *TemplateService {
	return &TemplateService{storage: storage}
}

func (s *TemplateService) GetTemplateByCode(ctx context.Context, code string) (*model.Template, error) {

	s.mu.RLock()
	loaded := s.byCode != nil
	s.mu.RUnlock()

	if !loaded {
		err := s.loadTemplates(ctx)
		if err != nil {
			return nil, err
		}
	}

	s.mu.RLock()
	cached, ok := s.byCode[code]
	s.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("шаблон с кодом %s не найден", code)
	}

	// if ok {
	// 	slog.Info("template from cache", "code", code)
	// }

	result := *cached

	return &result, nil
}

func (s *TemplateService) GetAllTemplates(ctx context.Context) ([]*model.Template, error) {

	s.mu.RLock()

	if s.byCode != nil {
		templates := s.templates
		s.mu.RUnlock()

		return templates, nil
	}

	s.mu.RUnlock()

	err := s.loadTemplates(ctx)
	if err != nil {
		return nil, err
	}

	s.mu.RLock()
	templates := s.templates
	s.mu.RUnlock()

	return templates, nil
}

func (s *TemplateService) GetTemplateByCodeAdmin(ctx context.Context, id int64) (*model.Template, error) {
	return s.storage.GetTemplateByCodeAdmin(ctx, id)
}

func (s *TemplateService) GetAllTemplatesAdmin(ctx context.Context) ([]*model.Template, error) {
	return s.storage.GetAllTemplatesAdmin(ctx)
}

func (s *TemplateService) UpdateTemplateAdmin(ctx context.Context, id int, update model.TemplateAdmin) error {

	err := s.storage.UpdateTemplateAdmin(ctx, id, update)
	if err != nil {
		return err
	}

	s.InvalidateCache()

	return nil
}

func (s *TemplateService) CreateTemplateAdmin(ctx context.Context, t model.TemplateAdmin) error {
	err := s.storage.CreateTemplateAdmin(ctx, t)
	if err != nil {
		return err
	}

	s.InvalidateCache()

	return nil
}

func (s *TemplateService) loadTemplates(ctx context.Context) error {
	const op = "service.template.loadTemplates"

	templates, err := s.storage.GetAllTemplatesForCache(ctx)
	if err != nil {
		return fmt.Errorf("%s: загрузка шаблонов в кэш: %w", op, err)
	}

	byCode := make(map[string]*model.Template)
	//s.templates = append(s.templates, templates...)
	for _, template := range templates {
		// slog.Info(
		// 	"template loaded",
		// 	"code", template.Code,
		// 	"operations_nil", template.Operations == nil,
		// 	"operations_len", len(template.Operations),
		// )

		byCode[template.Code] = template
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.templates = templates
	s.byCode = byCode

	//slog.Info("templates cache loaded", "count", len(byCode))

	return nil
}

func (s *TemplateService) InvalidateCache() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.templates = nil
	s.byCode = nil

	//slog.Info("template cache invalidated")
}
