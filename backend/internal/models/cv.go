package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	TemplateATSClean      = "ats-clean"
	TemplateModernSidebar = "modern-sidebar"
	TemplateExecutive     = "executive"
)

type CVTemplateInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Recommended bool   `json:"recommended"`
	Layout      string `json:"layout"`
}

type CVSectionsConfig struct {
	Summary       bool `json:"summary" bson:"summary"`
	Skills        bool `json:"skills" bson:"skills"`
	Experience    bool `json:"experience" bson:"experience"`
	Projects      bool `json:"projects" bson:"projects"`
	Education     bool `json:"education" bson:"education"`
	Awards        bool `json:"awards" bson:"awards"`
	Organizations bool `json:"organizations" bson:"organizations"`
}

type CVGenerateRequest struct {
	Template            string            `json:"template" bson:"template"`
	Lang                string            `json:"lang" bson:"lang"`
	HeadlineOverride    string            `json:"headlineOverride,omitempty" bson:"headlineOverride,omitempty"`
	SummaryOverride     string            `json:"summaryOverride,omitempty" bson:"summaryOverride,omitempty"`
	Phone               string            `json:"phone,omitempty" bson:"phone,omitempty"`
	Location            string            `json:"location,omitempty" bson:"location,omitempty"`
	Website             string            `json:"website,omitempty" bson:"website,omitempty"`
	Sections            *CVSectionsConfig `json:"sections,omitempty" bson:"sections,omitempty"`
	SelectedExperiences []int             `json:"selectedExperiences,omitempty" bson:"selectedExperiences,omitempty"`
	SelectedProjects    []int             `json:"selectedProjects,omitempty" bson:"selectedProjects,omitempty"`
	SelectedSkills      []string          `json:"selectedSkills,omitempty" bson:"selectedSkills,omitempty"`
}

type CVPreset struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name      string             `json:"name" bson:"name" validate:"required,min=1,max=80"`
	RoleTag   string             `json:"roleTag,omitempty" bson:"roleTag,omitempty"`
	Config    CVGenerateRequest  `json:"config" bson:"config"`
	IsPublic  bool               `json:"isPublic" bson:"isPublic"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt" bson:"updatedAt"`
}

type CVData struct {
	Name          string
	Headline      string
	Summary       string
	Email         string
	Phone         string
	Location      string
	Website       string
	Socials       []SocialItem
	Skills        []string
	Experiences   []ExperienceLocale
	Projects      []ProjectLocale
	Education     []EducationLocale
	Awards        []AwardLocale
	Organizations []OrganizationLocale
	Lang          string
	Sections      CVSectionsConfig
}

func DefaultCVSections() CVSectionsConfig {
	return CVSectionsConfig{
		Summary:       true,
		Skills:        true,
		Experience:    true,
		Projects:      true,
		Education:     true,
		Awards:        true,
		Organizations: true,
	}
}

func AvailableTemplates() []CVTemplateInfo {
	return []CVTemplateInfo{
		{
			ID:          TemplateATSClean,
			Name:        "ATS Clean",
			Description: "Single-column classic layout engineered for maximum ATS readability and clean hierarchy.",
			Recommended: true,
			Layout:      "single-column",
		},
		{
			ID:          TemplateModernSidebar,
			Name:        "Modern Sidebar",
			Description: "Two-column split with a dark monochrome sidebar for contact, skills, and education.",
			Recommended: false,
			Layout:      "two-column",
		},
		{
			ID:          TemplateExecutive,
			Name:        "Executive Minimal",
			Description: "Centered serif editorial typography with refined spacing for senior and lead roles.",
			Recommended: false,
			Layout:      "editorial",
		},
	}
}
