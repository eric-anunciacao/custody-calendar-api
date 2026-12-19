package config

const (
	defaultAuthorName  = "Eric Anunciação"
	defaultAuthorURL   = "https://www.linkedin.com/in/anunciacaoeric/"
	defaultAuthorEmail = "anunciacao.eric@gmail.com"
	defaultRepoName    = "custody-calendar-api"
	defaultRepoURL     = "https://github.com/eric-anunciacao/custody-calendar-api"
)

type FooterConfig struct {
	AuthorName  string
	AuthorURL   string
	AuthorEmail string
	RepoName    string
	RepoURL     string
}

func LoadFooterConfig() FooterConfig {
	return FooterConfig{
		AuthorName:  defaultAuthorName,
		AuthorURL:   defaultAuthorURL,
		AuthorEmail: defaultAuthorEmail,
		RepoName:    defaultRepoName,
		RepoURL:     defaultRepoURL,
	}
}
