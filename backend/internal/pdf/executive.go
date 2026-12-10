package pdf

import (
	"strings"

	"cv-landing-page-backend/internal/models"

	"github.com/go-pdf/fpdf"
)

func buildExecutive(data models.CVData) *fpdf.Fpdf {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetMargins(18, 16, 18)
	doc.SetAutoPageBreak(true, 16)
	doc.AddPage()

	tr := doc.UnicodeTranslatorFromDescriptor("")
	t := func(s string) string { return tr(sanitizeText(s)) }
	labels := labelsForLang(data.Lang)
	pageW, _ := doc.GetPageSize()
	contentW := pageW - 36

	// Centered Editorial Header
	doc.SetTextColor(9, 9, 11)
	doc.SetFont("Times", "B", 22)
	doc.CellFormat(contentW, 9, tr(strings.ToUpper(sanitizeText(data.Name))), "", 1, "C", false, 0, "")

	if h := sanitizeText(data.Headline); h != "" {
		doc.SetFont("Times", "I", 11)
		doc.SetTextColor(63, 63, 70)
		doc.CellFormat(contentW, 5.5, tr(h), "", 1, "C", false, 0, "")
	}

	if contacts := contactItems(data); len(contacts) > 0 {
		doc.Ln(1)
		doc.SetFont("Times", "", 9.2)
		doc.SetTextColor(82, 82, 91)
		doc.MultiCell(contentW, 4.6, tr(strings.Join(contacts, "  |  ")), "", "C", false)
	}

	// Double editorial rule
	doc.Ln(2.5)
	y := doc.GetY()
	doc.SetDrawColor(9, 9, 11)
	doc.SetLineWidth(0.5)
	doc.Line(18, y, pageW-18, y)
	doc.SetDrawColor(4, 120, 87)
	doc.SetLineWidth(0.2)
	doc.Line(18, y+1.2, pageW-18, y+1.2)
	doc.Ln(5)

	drawHeading := func(title string) {
		if doc.GetY() > 262 {
			doc.AddPage()
		}
		doc.SetFont("Times", "B", 10.5)
		doc.SetTextColor(9, 9, 11)
		doc.CellFormat(contentW, 5.5, tr(title), "", 1, "L", false, 0, "")
		doc.SetDrawColor(161, 161, 170)
		doc.SetLineWidth(0.25)
		ly := doc.GetY()
		doc.Line(18, ly, pageW-18, ly)
		doc.Ln(2.5)
	}

	if data.Sections.Summary && sanitizeText(data.Summary) != "" {
		drawHeading(labels.Summary)
		doc.SetFont("Times", "", 10.2)
		doc.SetTextColor(24, 24, 27)
		doc.MultiCell(contentW, 5.1, t(data.Summary), "", "L", false)
		doc.Ln(4.5)
	}

	if data.Sections.Experience && len(data.Experiences) > 0 {
		drawHeading(labels.Experience)
		for idx, exp := range data.Experiences {
			if doc.GetY() > 250 {
				doc.AddPage()
			}
			doc.SetFont("Times", "B", 10.6)
			doc.SetTextColor(9, 9, 11)
			doc.CellFormat(contentW*0.68, 5.2, t(exp.Position), "", 0, "L", false, 0, "")
			doc.SetFont("Times", "I", 9.6)
			doc.SetTextColor(82, 82, 91)
			doc.CellFormat(contentW*0.32, 5.2, t(exp.Period), "", 1, "R", false, 0, "")

			doc.SetFont("Times", "I", 9.8)
			doc.SetTextColor(63, 63, 70)
			companyLine := sanitizeText(exp.Company)
			if exp.Location != "" {
				companyLine += ", " + sanitizeText(exp.Location)
			}
			doc.MultiCell(contentW, 4.6, tr(companyLine), "", "L", false)
			doc.Ln(1)

			doc.SetFont("Times", "", 9.8)
			doc.SetTextColor(24, 24, 27)
			for _, bullet := range exp.Description {
				if clean := sanitizeText(bullet); clean != "" {
					doc.SetX(21)
					doc.CellFormat(3.5, 4.8, "-", "", 0, "L", false, 0, "")
					doc.MultiCell(contentW-6.5, 4.8, tr(clean), "", "L", false)
				}
			}
			if idx < len(data.Experiences)-1 {
				doc.Ln(3.5)
			}
		}
		doc.Ln(4.5)
	}

	if data.Sections.Projects && len(data.Projects) > 0 {
		drawHeading(labels.Projects)
		for idx, proj := range data.Projects {
			if doc.GetY() > 258 {
				doc.AddPage()
			}
			doc.SetFont("Times", "B", 10.2)
			doc.SetTextColor(9, 9, 11)
			linkText := trimURLScheme(sanitizeText(proj.Link))
			if linkText == "" {
				linkText = trimURLScheme(sanitizeText(proj.Github))
			}
			doc.CellFormat(contentW*0.62, 5, t(proj.Title), "", 0, "L", false, 0, "")
			doc.SetFont("Times", "I", 9)
			doc.SetTextColor(82, 82, 91)
			doc.CellFormat(contentW*0.38, 5, tr(linkText), "", 1, "R", false, 0, "")

			doc.SetFont("Times", "", 9.7)
			doc.SetTextColor(24, 24, 27)
			doc.MultiCell(contentW, 4.7, t(proj.Description), "", "L", false)
			if len(proj.Technologies) > 0 {
				doc.SetFont("Times", "I", 9)
				doc.SetTextColor(82, 82, 91)
				doc.MultiCell(contentW, 4.4, tr(labels.TechStack+": "+strings.Join(proj.Technologies, ", ")), "", "L", false)
			}
			if idx < len(data.Projects)-1 {
				doc.Ln(2.5)
			}
		}
		doc.Ln(4.5)
	}

	if data.Sections.Skills && len(data.Skills) > 0 {
		drawHeading(labels.Skills)
		doc.SetFont("Times", "", 9.8)
		doc.SetTextColor(24, 24, 27)
		doc.MultiCell(contentW, 4.9, tr(strings.Join(data.Skills, ", ")), "", "L", false)
		doc.Ln(4.5)
	}

	if data.Sections.Education && len(data.Education) > 0 {
		drawHeading(labels.Education)
		for idx, edu := range data.Education {
			if doc.GetY() > 262 {
				doc.AddPage()
			}
			doc.SetFont("Times", "B", 10.2)
			doc.SetTextColor(9, 9, 11)
			doc.CellFormat(contentW*0.72, 5, t(edu.Institution), "", 0, "L", false, 0, "")
			doc.SetFont("Times", "I", 9.2)
			doc.SetTextColor(82, 82, 91)
			doc.CellFormat(contentW*0.28, 5, t(edu.Period), "", 1, "R", false, 0, "")

			doc.SetFont("Times", "", 9.8)
			doc.SetTextColor(39, 39, 42)
			doc.MultiCell(contentW, 4.8, t(edu.Degree), "", "L", false)
			if idx < len(data.Education)-1 {
				doc.Ln(2.5)
			}
		}
		doc.Ln(4)
	}

	if data.Sections.Awards && len(data.Awards) > 0 {
		drawHeading(labels.Awards)
		for _, aw := range data.Awards {
			if doc.GetY() > 270 {
				doc.AddPage()
			}
			line := sanitizeText(aw.Title)
			if aw.Issuer != "" {
				line += ", " + sanitizeText(aw.Issuer)
			}
			doc.SetFont("Times", "", 9.6)
			doc.SetTextColor(24, 24, 27)
			doc.CellFormat(contentW*0.78, 4.8, tr(line), "", 0, "L", false, 0, "")
			doc.SetFont("Times", "I", 9.0)
			doc.SetTextColor(82, 82, 91)
			doc.CellFormat(contentW*0.22, 4.8, t(aw.Date), "", 1, "R", false, 0, "")
		}
		doc.Ln(3.5)
	}

	if data.Sections.Organizations && len(data.Organizations) > 0 {
		drawHeading(labels.Organizations)
		for _, org := range data.Organizations {
			if doc.GetY() > 270 {
				doc.AddPage()
			}
			line := sanitizeText(org.Role)
			if org.Organization != "" {
				line += ", " + sanitizeText(org.Organization)
			}
			doc.SetFont("Times", "", 9.6)
			doc.SetTextColor(24, 24, 27)
			doc.CellFormat(contentW*0.75, 4.8, tr(line), "", 0, "L", false, 0, "")
			doc.SetFont("Times", "I", 9.0)
			doc.SetTextColor(82, 82, 91)
			doc.CellFormat(contentW*0.25, 4.8, t(org.Period), "", 1, "R", false, 0, "")
		}
	}

	return doc
}
