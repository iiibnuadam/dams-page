package pdf

import (
	"bytes"
	"strings"

	"cv-landing-page-backend/internal/models"

	"github.com/go-pdf/fpdf"
)

type sectionLabels struct {
	Summary       string
	Skills        string
	Experience    string
	Projects      string
	Education     string
	Awards        string
	Organizations string
	Contact       string
	TechStack     string
}

func labelsForLang(lang string) sectionLabels {
	if strings.EqualFold(lang, "id") {
		return sectionLabels{
			Summary:       "RINGKASAN PROFIL",
			Skills:        "KEAHLIAN TEKNIS",
			Experience:    "PENGALAMAN KERJA",
			Projects:      "PROYEK PILIHAN",
			Education:     "PENDIDIKAN",
			Awards:        "PENGHARGAAN",
			Organizations: "ORGANISASI",
			Contact:       "KONTAK",
			TechStack:     "Teknologi",
		}
	}
	return sectionLabels{
		Summary:       "PROFESSIONAL SUMMARY",
		Skills:        "TECHNICAL SKILLS",
		Experience:    "WORK EXPERIENCE",
		Projects:      "SELECTED PROJECTS",
		Education:     "EDUCATION",
		Awards:        "AWARDS & HONORS",
		Organizations: "ORGANIZATIONS",
		Contact:       "CONTACT",
		TechStack:     "Stack",
	}
}

// sanitizeText normalizes common Unicode punctuation into CP1252-safe text
// so built-in PDF core fonts render crisply without garbled glyphs.
func sanitizeText(input string) string {
	replacer := strings.NewReplacer(
		"\u2014", " - ",
		"\u2013", "-",
		"\u2018", "'",
		"\u2019", "'",
		"\u201c", "\"",
		"\u201d", "\"",
		"\u2022", "-",
		"\u00a0", " ",
		"\u2026", "...",
		"\r\n", "\n",
		"\r", "\n",
	)
	cleaned := replacer.Replace(strings.TrimSpace(input))

	var b strings.Builder
	b.Grow(len(cleaned))
	for _, r := range cleaned {
		if r == '\n' || r == '\t' || (r >= 32 && r <= 126) || (r >= 160 && r <= 255) {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func contactItems(data models.CVData) []string {
	var items []string
	if v := sanitizeText(data.Email); v != "" {
		items = append(items, v)
	}
	if v := sanitizeText(data.Phone); v != "" {
		items = append(items, v)
	}
	if v := sanitizeText(data.Location); v != "" {
		items = append(items, v)
	}
	if v := sanitizeText(data.Website); v != "" {
		items = append(items, trimURLScheme(v))
	}
	for _, s := range data.Socials {
		if u := sanitizeText(s.URL); u != "" {
			items = append(items, trimURLScheme(u))
		}
	}
	return items
}

func trimURLScheme(raw string) string {
	out := strings.TrimPrefix(raw, "https://")
	out = strings.TrimPrefix(out, "http://")
	return strings.TrimSuffix(out, "/")
}

func GenerateCV(templateID string, data models.CVData) ([]byte, error) {
	var doc *fpdf.Fpdf
	switch templateID {
	case models.TemplateModernSidebar:
		doc = buildModernSidebar(data)
	case models.TemplateExecutive:
		doc = buildExecutive(data)
	default:
		doc = buildATSClean(data)
	}

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
