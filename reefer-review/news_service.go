package reeferreview

import "context"

type NewsService struct {
	Store       NewsRepository
	Sources     NewsSourceRegistry
	SourcesPath string
}

func (s NewsService) currentSources() (NewsSourceRegistry, error) {
	if s.SourcesPath != "" {
		return LoadNewsSourceRegistry(s.SourcesPath)
	}
	return s.Sources, ValidateNewsSourceRegistry(s.Sources)
}

func (s NewsService) validate() error {
	if s.Store == nil {
		return ErrInvalidInput
	}
	if _, err := s.currentSources(); err != nil {
		return err
	}
	return nil
}

func (s NewsService) sourceMap() (map[string]NewsSource, error) {
	if s.Store == nil {
		return nil, ErrInvalidInput
	}
	r, e := s.currentSources()
	if e != nil {
		return nil, e
	}
	m := map[string]NewsSource{}
	for _, v := range r.Sources {
		m[v.ID] = v
	}
	return m, nil
}
func (s NewsService) List(ctx context.Context, opts NewsListOptions) (NewsPage, error) {
	sources, err := s.sourceMap()
	if err != nil {
		return NewsPage{}, err
	}
	opts.sources = sources
	return s.Store.List(ctx, opts)
}

func (s NewsService) Get(ctx context.Context, id string) (ExternalNewsItem, error) {
	sources, err := s.sourceMap()
	if err != nil {
		return ExternalNewsItem{}, err
	}
	item, err := s.Store.Get(ctx, id)
	if err != nil {
		return ExternalNewsItem{}, err
	}
	item, visible := publicNewsItem(item, sources)
	if !visible {
		return ExternalNewsItem{}, ErrNotFound
	}
	return item, nil
}

func (s NewsService) Topics(ctx context.Context) ([]string, error) {
	sources, err := s.sourceMap()
	if err != nil {
		return nil, err
	}
	if store, ok := s.Store.(*FileNewsStore); ok {
		return store.topicsForSources(ctx, sources)
	}
	return s.Store.Topics(ctx)
}

func (s NewsService) PublicSources() ([]map[string]any, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	registry, err := s.currentSources()
	if err != nil {
		return nil, err
	}
	return registry.PublicSources(), nil
}
