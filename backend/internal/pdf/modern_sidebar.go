package pdf

import (
	"strings"

	"cv-landing-page-backend/internal/models"

	"github.com/go-pdf/fpdf"
)

func buildModernSidebar(data models.CVData) *fpdf.Fpdf {
	const (
		sidebarW  = 66.0
		pageW     = 210.0
		pageH     = 297.0
		mainLeft  = sidebarW + 10.0
		mainRight = 14.0
		mainW     = pageW - mainLeft - mainRight
	)

	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetMargins(mainLeft, 14, mainRight)
	doc.SetAutoPageBreak(true, 14)

	// Paint dark architectural sidebar on every page automatically
	doc.SetHeaderFunc(func() {
		doc.SetFillColor(18, 18, 20)
		doc.Rect(0, 0, sidebarW, pageH, "F")
		// Thin Signal Emerald vertical rule separating sidebar and main canvas
		doc.SetFillColor(16, 185, 129)
		doc.Rect(sidebarW, 0, 1.0, pageH, "F")
	})

	doc.AddPage()

	tr := doc.UnicodeTranslatorFromDescriptor("")
	t := func(s string) string { return tr(sanitizeText(s)) }
	labels := labelsForLang(data.Lang)

	// --- LEFT SIDEBAR CONTENT (Page 1) ---
	sideX := 8.0
	sideW := sidebarW - 16.0
	sideY := 16.0

	// Name in sidebar
	doc.SetXY(sideX, sideY)
	doc.SetTextColor(250, 250, 250)
	doc.SetFont("Helvetica", "B", 16)
	doc.MultiCell(sideW, 7, t(data.Name), "", "L", false)

	if h := sanitizeText(data.Headline); h != "" {
		doc.SetX(sideX)
		doc.SetFont("Helvetica", "", 9.2)
		doc.SetTextColor(16, 185, 129)
		doc.MultiCell(sideW, 4.6, tr(h), "", "L", false)
	}

	sideSection := func(title string) {
		doc.Ln(4)
		doc.SetX(sideX)
		doc.SetFont("Helvetica", "B", 8.5)
		doc.SetTextColor(16, 185, 129)
		doc.CellFormat(sideW, 4.5, tr(title), "", 1, "L", false, 0, "")
		doc.SetDrawColor(50, 50, 56)
		doc.SetLineWidth(0.25)
		ly := doc.GetY()
		doc.Line(sideX, ly, sideX+sideW, ly)
		doc.Ln(2)
	}

	// Contact in sidebar
	if contacts := contactItems(data); len(contacts) > 0 {
		sideSection(labels.Contact)
		doc.SetFont("Helvetica", "", 8.3)
		doc.SetTextColor(212, 212, 216)
		for _, item := range contacts {
			doc.SetX(sideX)
			doc.MultiCell(sideW, 4.3, tr(item), "", "L", false)
			doc.Ln(0.8)
		}
	}

	// Skills in sidebar (compact wrapped list so Education always has room below)
	if data.Sections.Skills && len(data.Skills) > 0 {
		sideSection(labels.Skills)
		cleaned := make([]string, 0, len(data.Skills))
		for _, sk := range data.Skills {
			if c := sanitizeText(sk); c != "" {
				cleaned = append(cleaned, c)
			}
		}
		if len(cleaned) > 0 {
			doc.SetX(sideX)
			doc.SetFont("Helvetica", "", 8.3)
			doc.SetTextColor(228, 228, 231)
			doc.MultiCell(sideW, 4.4, tr(strings.Join(cleaned, "  |  ")), "", "L", false)
		}
	}

	// Education in sidebar (falls back to main column if sidebar is full)
	eduInMainColumn := false
	if data.Sections.Education && len(data.Education) > 0 {
		if doc.GetY() < 245 {
			sideSection(labels.Education)
			for _, edu := range data.Education {
				if doc.GetY() > 272 {
					eduInMainColumn = true
					break
				}
				doc.SetX(sideX)
				doc.SetFont("Helvetica", "B", 8.5)
				doc.SetTextColor(250, 250, 250)
				doc.MultiCell(sideW, 4.2, t(edu.Institution), "", "L", false)

				doc.SetX(sideX)
				doc.SetFont("Helvetica", "", 8.2)
				doc.SetTextColor(212, 212, 216)
				doc.MultiCell(sideW, 4.0, t(edu.Degree), "", "L", false)

				doc.SetX(sideX)
				doc.SetFont("Helvetica", "", 7.8)
				doc.SetTextColor(161, 161, 170)
				doc.MultiCell(sideW, 3.8, t(edu.Period), "", "L", false)
				doc.Ln(2)
			}
		} else {
			eduInMainColumn = true
		}
	}

	// --- RIGHT MAIN COLUMN CONTENT ---
	doc.SetXY(mainLeft, 16)

	mainHeading := func(title string) {
		if doc.GetY() > 265 {
			doc.AddPage()
			doc.SetXY(mainLeft, 16)
		}
		doc.SetX(mainLeft)
		doc.SetFont("Helvetica", "B", 10)
		doc.SetTextColor(18, 18, 20)
		doc.CellFormat(mainW, 5.5, tr(title), "", 1, "L", false, 0, "")
		doc.SetDrawColor(16, 185, 129)
		doc.SetLineWidth(0.45)
		ly := doc.GetY()
		doc.Line(mainLeft, ly, mainLeft+22, ly)
		doc.SetDrawColor(228, 228, 231)
		doc.SetLineWidth(0.25)
		doc.Line(mainLeft+22, ly, mainLeft+mainW, ly)
		doc.Ln(3)
	}

	// Summary
	if data.Sections.Summary && sanitizeText(data.Summary) != "" {
		mainHeading(labels.Summary)
		doc.SetX(mainLeft)
		doc.SetFont("Helvetica", "", 9.3)
		doc.SetTextColor(39, 39, 42)
		doc.MultiCell(mainW, 4.8, t(data.Summary), "", "L", false)
		doc.Ln(4)
	}

	// Experience
	if data.Sections.Experience && len(data.Experiences) > 0 {
		mainHeading(labels.Experience)
		for idx, exp := range data.Experiences {
			if doc.GetY() > 250 {
				doc.AddPage()
				doc.SetXY(mainLeft, 16)
			}
			doc.SetX(mainLeft)
			doc.SetFont("Helvetica", "B", 9.8)
			doc.SetTextColor(18, 18, 20)
			doc.CellFormat(mainW*0.65, 5, t(exp.Position), "", 0, "L", false, 0, "")
			doc.SetFont("Helvetica", "", 8.5)
			doc.SetTextColor(113, 113, 122)
			doc.CellFormat(mainW*0.35, 5, t(exp.Period), "", 1, "R", false, 0, "")

			doc.SetX(mainLeft)
			doc.SetFont("Helvetica", "B", 8.8)
			doc.SetTextColor(4, 120, 87)
			meta := sanitizeText(exp.Company)
			if exp.Location != "" {
				meta += "  |  " + sanitizeText(exp.Location)
			}
			doc.MultiCell(mainW, 4.4, tr(meta), "", "L", false)
			doc.Ln(0.8)

			doc.SetFont("Helvetica", "", 9.0)
			doc.SetTextColor(39, 39, 42)
			for _, bullet := range exp.Description {
				if clean := sanitizeText(bullet); clean != "" {
					doc.SetX(mainLeft + 2)
					doc.CellFormat(3.5, 4.4, "-", "", 0, "L", false, 0, "")
					doc.MultiCell(mainW-5.5, 4.4, tr(clean), "", "L", false)
				}
			}

			if len(exp.Skills) > 0 {
				doc.SetX(mainLeft + 2)
				doc.SetFont("Helvetica", "I", 8.3)
				doc.SetTextColor(113, 113, 122)
				doc.MultiCell(mainW-2, 4.0, tr(labels.TechStack+": "+strings.Join(exp.Skills, ", ")), "", "L", false)
			}

			if idx < len(data.Experiences)-1 {
				doc.Ln(3)
			}
		}
		doc.Ln(4)
	}

	// Projects
	if data.Sections.Projects && len(data.Projects) > 0 {
		mainHeading(labels.Projects)
		for idx, proj := range data.Projects {
			if doc.GetY() > 255 {
				doc.AddPage()
				doc.SetXY(mainLeft, 16)
			}
			doc.SetX(mainLeft)
			doc.SetFont("Helvetica", "B", 9.5)
			doc.SetTextColor(18, 18, 20)
			doc.CellFormat(mainW*0.62, 4.8, t(proj.Title), "", 0, "L", false, 0, "")
			linkText := trimURLScheme(sanitizeText(proj.Link))
			if linkText == "" {
				linkText = trimURLScheme(sanitizeText(proj.Github))
			}
			doc.SetFont("Helvetica", "", 8.2)
			doc.SetTextColor(4, 120, 87)
			doc.CellFormat(mainW*0.38, 4.8, tr(linkText), "", 1, "R", false, 0, "")

			doc.SetX(mainLeft)
			doc.SetFont("Helvetica", "", 8.9)
			doc.SetTextColor(39, 39, 42)
			doc.MultiCell(mainW, 4.4, t(proj.Description), "", "L", false)

			if len(proj.Technologies) > 0 {
				doc.SetX(mainLeft)
				doc.SetFont("Helvetica", "I", 8.2)
				doc.SetTextColor(113, 113, 122)
				doc.MultiCell(mainW, 4.0, tr(strings.Join(proj.Technologies, "  |  ")), "", "L", false)
			}

			if idx < len(data.Projects)-1 {
				doc.Ln(2.5)
			}
		}
		doc.Ln(4)
	}

	// Awards & Organizations in main column
	if data.Sections.Awards && len(data.Awards) > 0 {
		mainHeading(labels.Awards)
		for _, aw := range data.Awards {
			if doc.GetY() > 270 {
				doc.AddPage()
				doc.SetXY(mainLeft, 16)
			}
			doc.SetX(mainLeft)
			doc.SetFont("Helvetica", "B", 8.8)
			doc.SetTextColor(18, 18, 20)
			line := sanitizeText(aw.Title)
			if aw.Issuer != "" {
				line += " (" + sanitizeText(aw.Issuer) + ")"
			}
			doc.CellFormat(mainW*0.76, 4.6, tr(line), "", 0, "L", false, 0, "")
			doc.SetFont("Helvetica", "", 8.2)
			doc.SetTextColor(113, 113, 122)
			doc.CellFormat(mainW*0.24, 4.6, t(aw.Date), "", 1, "R", false, 0, "")
		}
		doc.Ln(3)
	}

	if data.Sections.Organizations && len(data.Organizations) > 0 {
		mainHeading(labels.Organizations)
		for _, org := range data.Organizations {
			if doc.GetY() > 270 {
				doc.AddPage()
				doc.SetXY(mainLeft, 16)
			}
			doc.SetX(mainLeft)
			doc.SetFont("Helvetica", "", 8.8)
			doc.SetTextColor(39, 39, 42)
			line := sanitizeText(org.Role)
			if org.Organization != "" {
				line += " - " + sanitizeText(org.Organization)
			}
			doc.CellFormat(mainW*0.74, 4.6, tr(line), "", 0, "L", false, 0, "")
			doc.SetFont("Helvetica", "", 8.2)
			doc.SetTextColor(113, 113, 122)
			doc.CellFormat(mainW*0.26, 4.6, t(org.Period), "", 1, "R", false, 0, "")
		}
	}

	if eduInMainColumn && len(data.Education) > 0 {
		doc.Ln(3)
		mainHeading(labels.Education)
		for idx, edu := range data.Education {
			if doc.GetY() > 265 {
				doc.AddPage()
				doc.SetXY(mainLeft, 16)
			}
			doc.SetX(mainLeft)
			doc.SetFont("Helvetica", "B", 9.2)
			doc.SetTextColor(18, 18, 20)
			doc.CellFormat(mainW*0.72, 4.8, t(edu.Institution), "", 0, "L", false, 0, "")
			doc.SetFont("Helvetica", "", 8.2)
			doc.SetTextColor(113, 113, 122)
			doc.CellFormat(mainW*0.28, 4.8, t(edu.Period), "", 1, "R", false, 0, "")

			doc.SetX(mainLeft)
			doc.SetFont("Helvetica", "", 8.8)
			doc.SetTextColor(39, 39, 42)
			doc.MultiCell(mainW, 4.4, t(edu.Degree), "", "L", false)
			if idx < len(data.Education)-1 {
				doc.Ln(2)
			}
		}
	}

	return doc
}
