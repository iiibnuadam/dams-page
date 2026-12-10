package pdf

import (
	"strings"

	"cv-landing-page-backend/internal/models"

	"github.com/go-pdf/fpdf"
)

func buildATSClean(data models.CVData) *fpdf.Fpdf {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetMargins(16, 14, 16)
	doc.SetAutoPageBreak(true, 14)
	doc.AddPage()

	tr := doc.UnicodeTranslatorFromDescriptor("")
	t := func(s string) string { return tr(sanitizeText(s)) }
	labels := labelsForLang(data.Lang)
	pageW, _ := doc.GetPageSize()
	contentW := pageW - 32

	// Header: Name
	doc.SetTextColor(15, 23, 42)
	doc.SetFont("Helvetica", "B", 19)
	doc.CellFormat(contentW, 8, t(data.Name), "", 1, "L", false, 0, "")

	// Headline
	if h := sanitizeText(data.Headline); h != "" {
		doc.SetFont("Helvetica", "", 10.5)
		doc.SetTextColor(55, 65, 81)
		doc.CellFormat(contentW, 5.5, tr(h), "", 1, "L", false, 0, "")
	}

	// Contact line
	if contacts := contactItems(data); len(contacts) > 0 {
		doc.SetFont("Helvetica", "", 8.8)
		doc.SetTextColor(75, 85, 99)
		doc.MultiCell(contentW, 4.5, tr(strings.Join(contacts, "  |  ")), "", "L", false)
	}

	doc.Ln(2)
	doc.SetDrawColor(30, 41, 59)
	doc.SetLineWidth(0.45)
	y := doc.GetY()
	doc.Line(16, y, pageW-16, y)
	doc.Ln(4)

	drawSectionHeading := func(title string) {
		if doc.GetY() > 265 {
			doc.AddPage()
		}
		doc.SetFont("Helvetica", "B", 10)
		doc.SetTextColor(15, 23, 42)
		doc.CellFormat(contentW, 5.5, tr(title), "", 1, "L", false, 0, "")
		doc.SetDrawColor(203, 213, 225)
		doc.SetLineWidth(0.3)
		lineY := doc.GetY()
		doc.Line(16, lineY, pageW-16, lineY)
		doc.Ln(2.5)
	}

	// Summary
	if data.Sections.Summary && sanitizeText(data.Summary) != "" {
		drawSectionHeading(labels.Summary)
		doc.SetFont("Helvetica", "", 9.5)
		doc.SetTextColor(31, 41, 55)
		doc.MultiCell(contentW, 4.8, t(data.Summary), "", "L", false)
		doc.Ln(4)
	}

	// Skills
	if data.Sections.Skills && len(data.Skills) > 0 {
		drawSectionHeading(labels.Skills)
		doc.SetFont("Helvetica", "", 9.3)
		doc.SetTextColor(31, 41, 55)
		cleanedSkills := make([]string, 0, len(data.Skills))
		for _, sk := range data.Skills {
			if s := sanitizeText(sk); s != "" {
				cleanedSkills = append(cleanedSkills, s)
			}
		}
		doc.MultiCell(contentW, 4.8, tr(strings.Join(cleanedSkills, "  |  ")), "", "L", false)
		doc.Ln(4)
	}

	// Work Experience
	if data.Sections.Experience && len(data.Experiences) > 0 {
		drawSectionHeading(labels.Experience)
		for idx, exp := range data.Experiences {
			if doc.GetY() > 255 {
				doc.AddPage()
			}
			// Position + Period
			doc.SetFont("Helvetica", "B", 10)
			doc.SetTextColor(15, 23, 42)
			doc.CellFormat(contentW*0.68, 5, t(exp.Position), "", 0, "L", false, 0, "")
			doc.SetFont("Helvetica", "", 9)
			doc.SetTextColor(75, 85, 99)
			doc.CellFormat(contentW*0.32, 5, t(exp.Period), "", 1, "R", false, 0, "")

			// Company + Location/Type
			companyLine := sanitizeText(exp.Company)
			if exp.Type != "" {
				companyLine += " (" + sanitizeText(exp.Type) + ")"
			}
			doc.SetFont("Helvetica", "I", 9.3)
			doc.SetTextColor(55, 65, 81)
			doc.CellFormat(contentW*0.68, 4.6, tr(companyLine), "", 0, "L", false, 0, "")
			doc.SetFont("Helvetica", "", 8.8)
			doc.SetTextColor(100, 116, 139)
			doc.CellFormat(contentW*0.32, 4.6, t(exp.Location), "", 1, "R", false, 0, "")

			doc.Ln(1)
			doc.SetFont("Helvetica", "", 9.2)
			doc.SetTextColor(31, 41, 55)
			for _, bullet := range exp.Description {
				bText := sanitizeText(bullet)
				if bText == "" {
					continue
				}
				doc.SetX(18)
				doc.CellFormat(3.5, 4.5, "-", "", 0, "L", false, 0, "")
				doc.MultiCell(contentW-5.5, 4.5, tr(bText), "", "L", false)
			}

			if len(exp.Skills) > 0 {
				doc.SetX(18)
				doc.SetFont("Helvetica", "I", 8.5)
				doc.SetTextColor(100, 116, 139)
				doc.MultiCell(contentW-2, 4.2, tr(labels.TechStack+": "+strings.Join(exp.Skills, ", ")), "", "L", false)
			}

			if idx < len(data.Experiences)-1 {
				doc.Ln(3)
			}
		}
		doc.Ln(4)
	}

	// Projects
	if data.Sections.Projects && len(data.Projects) > 0 {
		drawSectionHeading(labels.Projects)
		for idx, proj := range data.Projects {
			if doc.GetY() > 260 {
				doc.AddPage()
			}
			doc.SetFont("Helvetica", "B", 9.8)
			doc.SetTextColor(15, 23, 42)
			linkText := trimURLScheme(sanitizeText(proj.Link))
			if linkText == "" {
				linkText = trimURLScheme(sanitizeText(proj.Github))
			}
			doc.CellFormat(contentW*0.62, 5, t(proj.Title), "", 0, "L", false, 0, "")
			doc.SetFont("Helvetica", "", 8.5)
			doc.SetTextColor(75, 85, 99)
			doc.CellFormat(contentW*0.38, 5, tr(linkText), "", 1, "R", false, 0, "")

			doc.SetFont("Helvetica", "", 9.1)
			doc.SetTextColor(31, 41, 55)
			doc.MultiCell(contentW, 4.5, t(proj.Description), "", "L", false)

			if len(proj.Technologies) > 0 {
				doc.SetFont("Helvetica", "I", 8.5)
				doc.SetTextColor(100, 116, 139)
				doc.MultiCell(contentW, 4.2, tr(labels.TechStack+": "+strings.Join(proj.Technologies, ", ")), "", "L", false)
			}

			if idx < len(data.Projects)-1 {
				doc.Ln(2.5)
			}
		}
		doc.Ln(4)
	}

	// Education
	if data.Sections.Education && len(data.Education) > 0 {
		drawSectionHeading(labels.Education)
		for idx, edu := range data.Education {
			if doc.GetY() > 265 {
				doc.AddPage()
			}
			doc.SetFont("Helvetica", "B", 9.8)
			doc.SetTextColor(15, 23, 42)
			doc.CellFormat(contentW*0.72, 5, t(edu.Institution), "", 0, "L", false, 0, "")
			doc.SetFont("Helvetica", "", 8.8)
			doc.SetTextColor(75, 85, 99)
			doc.CellFormat(contentW*0.28, 5, t(edu.Period), "", 1, "R", false, 0, "")

			doc.SetFont("Helvetica", "", 9.2)
			doc.SetTextColor(55, 65, 81)
			doc.MultiCell(contentW, 4.6, t(edu.Degree), "", "L", false)

			for _, d := range edu.Description {
				if clean := sanitizeText(d); clean != "" {
					doc.SetX(18)
					doc.SetFont("Helvetica", "", 8.8)
					doc.SetTextColor(75, 85, 99)
					doc.CellFormat(3.5, 4.3, "-", "", 0, "L", false, 0, "")
					doc.MultiCell(contentW-5.5, 4.3, tr(clean), "", "L", false)
				}
			}
			if idx < len(data.Education)-1 {
				doc.Ln(2.5)
			}
		}
		doc.Ln(4)
	}

	// Awards
	if data.Sections.Awards && len(data.Awards) > 0 {
		drawSectionHeading(labels.Awards)
		for _, aw := range data.Awards {
			if doc.GetY() > 272 {
				doc.AddPage()
			}
			titleLine := sanitizeText(aw.Title)
			if aw.Issuer != "" {
				titleLine += " - " + sanitizeText(aw.Issuer)
			}
			doc.SetFont("Helvetica", "B", 9.2)
			doc.SetTextColor(15, 23, 42)
			doc.CellFormat(contentW*0.78, 4.8, tr(titleLine), "", 0, "L", false, 0, "")
			doc.SetFont("Helvetica", "", 8.6)
			doc.SetTextColor(100, 116, 139)
			doc.CellFormat(contentW*0.22, 4.8, t(aw.Date), "", 1, "R", false, 0, "")
		}
		doc.Ln(4)
	}

	// Organizations
	if data.Sections.Organizations && len(data.Organizations) > 0 {
		drawSectionHeading(labels.Organizations)
		for _, org := range data.Organizations {
			if doc.GetY() > 272 {
				doc.AddPage()
			}
			line := sanitizeText(org.Role)
			if org.Organization != "" {
				line += " - " + sanitizeText(org.Organization)
			}
			doc.SetFont("Helvetica", "", 9.2)
			doc.SetTextColor(31, 41, 55)
			doc.CellFormat(contentW*0.75, 4.8, tr(line), "", 0, "L", false, 0, "")
			doc.SetFont("Helvetica", "", 8.6)
			doc.SetTextColor(100, 116, 139)
			doc.CellFormat(contentW*0.25, 4.8, t(org.Period), "", 1, "R", false, 0, "")
		}
	}

	return doc
}
