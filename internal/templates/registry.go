package templates

// Template represents a starter site blueprint.
type Template struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Plugins     []string `json:"plugins"` // Plugin slugs
	Theme       string   `json:"theme"`   // Theme slug
	Thumbnail   string   `json:"thumbnail"`
}

// Registry holds the list of available templates.
var Registry = []Template{
	{
		ID:          "blank",
		Name:        "Boş WordPress",
		Description: "Sadece çekirdek WordPress kurulumu. Temiz bir başlangıç için.",
		Plugins:     []string{},
		Theme:       "twentytwentyfour",
		Thumbnail:   "/assets/templates/blank.png",
	},
	{
		ID:          "woocommerce",
		Name:        "E-Ticaret Başlangıç",
		Description: "WooCommerce ve Storefront teması ile satışa hazır mağaza.",
		Plugins:     []string{"woocommerce", "stripe-payments"},
		Theme:       "storefront",
		Thumbnail:   "/assets/templates/woocommerce.png",
	},
	{
		ID:          "elementor",
		Name:        "Elementor Portfolio",
		Description: "Elementor sayfa yapıcı ve Hello teması ile modern tasarımlar.",
		Plugins:     []string{"elementor"},
		Theme:       "hello-elementor",
		Thumbnail:   "/assets/templates/elementor.png",
	},
	{
		ID:          "blog",
		Name:        "Kişisel Blog",
		Description: "SEO ve performans odaklı, yazarlar için ideal kurulum.",
		Plugins:     []string{"yoast-seo", "jetpack"},
		Theme:       "astra",
		Thumbnail:   "/assets/templates/blog.png",
	},
}

// GetTemplate returns a template by ID.
func GetTemplate(id string) *Template {
	for _, t := range Registry {
		if t.ID == id {
			return &t
		}
	}
	return nil
}

// ListTemplates returns all available templates.
func ListTemplates() []Template {
	return Registry
}
