package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type LocalizedString struct {
	EN string `json:"en" bson:"en" validate:"required,min=1"`
	ID string `json:"id" bson:"id" validate:"required,min=1"`
}

type OptionalLocalizedString struct {
	EN string `json:"en,omitempty" bson:"en,omitempty"`
	ID string `json:"id,omitempty" bson:"id,omitempty"`
}

type NavLogo struct {
	Light string `json:"light,omitempty" bson:"light,omitempty"`
	Dark  string `json:"dark,omitempty" bson:"dark,omitempty"`
}

type NavSection struct {
	Logo       NavLogo         `json:"logo" bson:"logo"`
	Experience LocalizedString `json:"experience" bson:"experience" validate:"required"`
	Education  LocalizedString `json:"education" bson:"education" validate:"required"`
	Projects   LocalizedString `json:"projects" bson:"projects" validate:"required"`
	Contact    LocalizedString `json:"contact" bson:"contact" validate:"required"`
}

type HeroStatus struct {
	Variant string `json:"variant" bson:"variant" validate:"required,oneof=available open busy"`
}

type HeroCredential struct {
	Value OptionalLocalizedString `json:"value" bson:"value"`
	Label OptionalLocalizedString `json:"label" bson:"label"`
	Sub   OptionalLocalizedString `json:"sub" bson:"sub"`
	Href  string                  `json:"href,omitempty" bson:"href,omitempty"`
}

type HeroSection struct {
	Image       string                  `json:"image,omitempty" bson:"image"`
	Headline    OptionalLocalizedString `json:"headline" bson:"headline"`
	Location    string                  `json:"location,omitempty" bson:"location"`
	Credentials []HeroCredential        `json:"credentials,omitempty" bson:"credentials"`
	Name        LocalizedString         `json:"name" bson:"name" validate:"required"`
	Tags        []string                `json:"tags" bson:"tags" validate:"required,min=1"`
	Description LocalizedString         `json:"description" bson:"description" validate:"required"`
	CTA         LocalizedString         `json:"cta" bson:"cta" validate:"required"`
	Contact     LocalizedString         `json:"contact" bson:"contact" validate:"required"`
	Status      HeroStatus              `json:"status" bson:"status" validate:"required"`
	Skills      []string                `json:"skills" bson:"skills" validate:"required,min=1"`
}

type ExperienceLocale struct {
	Position    string   `json:"position" bson:"position" validate:"required,min=1"`
	Company     string   `json:"company" bson:"company" validate:"required,min=1"`
	Logo        string   `json:"logo,omitempty" bson:"logo,omitempty"`
	Location    string   `json:"location" bson:"location" validate:"required,min=1"`
	Type        string   `json:"type" bson:"type" validate:"required,min=1"`
	Period      string   `json:"period" bson:"period" validate:"required,min=1"`
	Duration    string   `json:"duration" bson:"duration" validate:"required,min=1"`
	Description []string `json:"description" bson:"description" validate:"required,min=1"`
	Skills      []string `json:"skills,omitempty" bson:"skills,omitempty"`
}

type ExperienceItem struct {
	EN ExperienceLocale `json:"en" bson:"en" validate:"required"`
	ID ExperienceLocale `json:"id" bson:"id" validate:"required"`
}

type WorkExperienceSection struct {
	Title       LocalizedString  `json:"title" bson:"title" validate:"required"`
	Experiences []ExperienceItem `json:"experiences" bson:"experiences" validate:"dive"`
}

type EducationLocale struct {
	Institution string   `json:"institution" bson:"institution" validate:"required,min=1"`
	Degree      string   `json:"degree" bson:"degree" validate:"required,min=1"`
	Period      string   `json:"period" bson:"period" validate:"required,min=1"`
	Description []string `json:"description,omitempty" bson:"description,omitempty"`
}

type EducationItem struct {
	EN EducationLocale `json:"en" bson:"en" validate:"required"`
	ID EducationLocale `json:"id" bson:"id" validate:"required"`
}

type AwardLocale struct {
	Title          string `json:"title" bson:"title" validate:"required,min=1"`
	Issuer         string `json:"issuer" bson:"issuer" validate:"required,min=1"`
	Date           string `json:"date" bson:"date" validate:"required,min=1"`
	AssociatedWith string `json:"associatedWith,omitempty" bson:"associatedWith,omitempty"`
	Type           string `json:"type,omitempty" bson:"type,omitempty" validate:"omitempty,oneof=gold silver bronze star"`
}

type AwardItem struct {
	EN AwardLocale `json:"en" bson:"en" validate:"required"`
	ID AwardLocale `json:"id" bson:"id" validate:"required"`
}

type OrganizationLocale struct {
	Role           string `json:"role" bson:"role" validate:"required,min=1"`
	Organization   string `json:"organization" bson:"organization" validate:"required,min=1"`
	Period         string `json:"period" bson:"period" validate:"required,min=1"`
	AssociatedWith string `json:"associatedWith,omitempty" bson:"associatedWith,omitempty"`
}

type OrganizationItem struct {
	EN OrganizationLocale `json:"en" bson:"en" validate:"required"`
	ID OrganizationLocale `json:"id" bson:"id" validate:"required"`
}

type EducationAndAwardsSection struct {
	Title              LocalizedString    `json:"title" bson:"title" validate:"required"`
	EducationTitle     LocalizedString    `json:"educationTitle" bson:"educationTitle" validate:"required"`
	AwardsTitle        LocalizedString    `json:"awardsTitle" bson:"awardsTitle" validate:"required"`
	OrganizationsTitle LocalizedString    `json:"organizationsTitle" bson:"organizationsTitle" validate:"required"`
	Education          []EducationItem    `json:"education" bson:"education" validate:"dive"`
	Awards             []AwardItem        `json:"awards" bson:"awards" validate:"dive"`
	Organizations      []OrganizationItem `json:"organizations" bson:"organizations" validate:"dive"`
}

type ProjectLocale struct {
	Title             string   `json:"title" bson:"title" validate:"required,min=1"`
	Description       string   `json:"description" bson:"description" validate:"required,min=1"`
	Technologies      []string `json:"technologies" bson:"technologies" validate:"required,min=1"`
	Link              string   `json:"link,omitempty" bson:"link,omitempty"`
	Github            string   `json:"github,omitempty" bson:"github,omitempty"`
	Category          string   `json:"category,omitempty" bson:"category,omitempty"`
	Role              string   `json:"role,omitempty" bson:"role,omitempty"`
	ImpactMetric      string   `json:"impactMetric,omitempty" bson:"impactMetric,omitempty"`
	ArchitectureNotes []string `json:"architectureNotes,omitempty" bson:"architectureNotes,omitempty"`
}

type ProjectItem struct {
	EN ProjectLocale `json:"en" bson:"en" validate:"required"`
	ID ProjectLocale `json:"id" bson:"id" validate:"required"`
}

type ProjectsSection struct {
	Title          LocalizedString         `json:"title" bson:"title" validate:"required"`
	Subtitle       OptionalLocalizedString `json:"subtitle,omitempty" bson:"subtitle,omitempty"`
	MoreComingSoon OptionalLocalizedString `json:"moreComingSoon,omitempty" bson:"moreComingSoon,omitempty"`
	ViewProject    OptionalLocalizedString `json:"viewProject,omitempty" bson:"viewProject,omitempty"`
	LiveDemo       OptionalLocalizedString `json:"liveDemo,omitempty" bson:"liveDemo,omitempty"`
	Items          []ProjectItem           `json:"items" bson:"items" validate:"dive"`
}

type SocialItem struct {
	Platform string `json:"platform" bson:"platform" validate:"required,min=1"`
	URL      string `json:"url" bson:"url" validate:"required,url"`
}

type ContactSection struct {
	Title       LocalizedString `json:"title" bson:"title" validate:"required"`
	Description LocalizedString `json:"description" bson:"description" validate:"required"`
	Email       string          `json:"email" bson:"email" validate:"required,email"`
	Socials     []SocialItem    `json:"socials" bson:"socials" validate:"dive"`
	CTA         LocalizedString `json:"cta" bson:"cta" validate:"required"`
}

type FooterSection struct {
	Rights LocalizedString `json:"rights" bson:"rights" validate:"required"`
}

type SettingsSection struct {
	SectionOrder []string `json:"sectionOrder" bson:"sectionOrder" validate:"required"`
}

type User struct {
	ID       primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Username string             `json:"username" bson:"username"`
	Name     string             `json:"name" bson:"name"`
	Email    string             `json:"email" bson:"email"`
	Password string             `json:"-" bson:"password"`
	Role     string             `json:"role" bson:"role"`
}

type ProfileUpdateRequest struct {
	Name            string `json:"name" validate:"required,min=1"`
	CurrentPassword string `json:"currentPassword" validate:"required,min=1"`
	NewPassword     string `json:"newPassword,omitempty" validate:"omitempty,min=6"`
}
