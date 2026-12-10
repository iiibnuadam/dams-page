package pdf

import (
	"bytes"
	"testing"

	"cv-landing-page-backend/internal/models"
)

func sampleCVData(lang string) models.CVData {
	return models.CVData{
		Name:     "Ibnu Adam",
		Headline: "Frontend Developer | Core Systems Engineer",
		Summary:  "Software Engineer with 5+ years of production experience building enterprise design systems, resilient web apps, and micro-frontends.",
		Email:    "ibnuadam.biz@gmail.com",
		Location: "Jakarta, Indonesia",
		Website:  "https://ibnuadam.dev",
		Socials: []models.SocialItem{
			{Platform: "GitHub", URL: "https://github.com/ibnuadam"},
			{Platform: "LinkedIn", URL: "https://linkedin.com/in/ibnuadam"},
		},
		Skills: []string{"React", "Next.js", "Vue.js", "Nuxt 3", "TypeScript", "Go", "Docker", "Tailwind CSS"},
		Experiences: []models.ExperienceLocale{
			{
				Position: "Senior Frontend Engineer",
				Company:  "PT Pegadaian",
				Location: "Jakarta, Indonesia",
				Type:     "Full-time",
				Period:   "2023 - Present",
				Duration: "2 yrs",
				Description: []string{
					"Architected micro-frontend modules serving millions of users with strict Core Web Vitals budgets.",
					"Maintained internal design system packages across 10+ product squads.",
				},
				Skills: []string{"Vue.js", "Nuxt 3", "TypeScript"},
			},
			{
				Position: "Frontend Engineer",
				Company:  "GITS Indonesia",
				Location: "Bandung, Indonesia",
				Type:     "Full-time",
				Period:   "2021 - 2023",
				Duration: "2 yrs",
				Description: []string{
					"Built Morpheme UI enterprise component library and client portals.",
				},
				Skills: []string{"React", "TypeScript", "Tailwind CSS"},
			},
		},
		Projects: []models.ProjectLocale{
			{
				Title:        "BimbelKu",
				Description:  "Online tutoring platform with live scheduling, billing, and interactive student dashboards.",
				Technologies: []string{"Next.js", "Go", "MongoDB"},
				Link:         "https://bimbelku.web.id",
			},
		},
		Education: []models.EducationLocale{
			{
				Institution: "Universitas Negeri Yogyakarta",
				Degree:      "B.Sc. in Informatics Engineering (GPA 3.79, Cum Laude)",
				Period:      "2018 - 2022",
			},
		},
		Awards: []models.AwardLocale{
			{
				Title:  "Outstanding Student (Mawapres)",
				Issuer: "Universitas Negeri Yogyakarta",
				Date:   "2021",
			},
		},
		Organizations: []models.OrganizationLocale{
			{
				Role:         "Head of Technology Division",
				Organization: "HIMATIKA UNY",
				Period:       "2020 - 2021",
			},
		},
		Lang:     lang,
		Sections: models.DefaultCVSections(),
	}
}

func TestGenerateAllTemplates(t *testing.T) {
	templates := []string{
		models.TemplateATSClean,
		models.TemplateModernSidebar,
		models.TemplateExecutive,
	}
	langs := []string{"en", "id"}

	for _, tpl := range templates {
		for _, lang := range langs {
			t.Run(tpl+"_"+lang, func(t *testing.T) {
				out, err := GenerateCV(tpl, sampleCVData(lang))
				if err != nil {
					t.Fatalf("GenerateCV(%s, %s) failed: %v", tpl, lang, err)
				}
				if len(out) < 1000 {
					t.Fatalf("expected PDF bytes > 1000, got %d", len(out))
				}
				if !bytes.HasPrefix(out, []byte("%PDF-")) {
					t.Fatalf("expected valid PDF header, got %q", string(out[:min(16, len(out))]))
				}
			})
		}
	}
}
