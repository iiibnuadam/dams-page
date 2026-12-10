"use client";

import { useState, useEffect, useCallback, useRef } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import {
  Download,
  RefreshCw,
  FileText,
  Check,
  ExternalLink,
  AlertCircle,
  Bookmark,
  Trash2,
  SlidersHorizontal,
  ChevronDown,
  ChevronUp,
  Loader2,
} from "lucide-react";
import { toast } from "sonner";
import {
  WorkExperience as WorkExperienceType,
  Projects as ProjectsType,
} from "@/types/portfolio";

export type CVTemplateId = "ats-clean" | "modern-sidebar" | "executive";

export interface CVSectionsConfig {
  summary: boolean;
  skills: boolean;
  experience: boolean;
  projects: boolean;
  education: boolean;
  awards: boolean;
  organizations: boolean;
}

export interface CVConfigPayload {
  template: CVTemplateId;
  lang: "en" | "id";
  headlineOverride?: string;
  summaryOverride?: string;
  phone?: string;
  location?: string;
  website?: string;
  sections: CVSectionsConfig;
  selectedExperiences?: number[];
  selectedProjects?: number[];
  selectedSkills?: string[];
}

interface CVPreset {
  id: string;
  name: string;
  roleTag?: string;
  config: CVConfigPayload;
  isPublic?: boolean;
  updatedAt: string;
}

interface TemplateOption {
  id: CVTemplateId;
  name: string;
  descriptionEn: string;
  descriptionId: string;
  recommended?: boolean;
}

const TEMPLATES: TemplateOption[] = [
  {
    id: "ats-clean",
    name: "ATS Clean",
    descriptionEn: "Single-column classic layout built for ATS scanners and fast screening.",
    descriptionId: "Layout 1 kolom klasik yang rapi dan mudah dibaca sistem ATS.",
    recommended: true,
  },
  {
    id: "modern-sidebar",
    name: "Modern Sidebar",
    descriptionEn: "Two-column split with dark sidebar for contact, skills, and education.",
    descriptionId: "Layout 2 kolom dengan sidebar gelap untuk kontak, keahlian, dan pendidikan.",
  },
  {
    id: "executive",
    name: "Executive Minimal",
    descriptionEn: "Centered serif typography with balanced whitespace for senior roles.",
    descriptionId: "Tipografi serif editorial dengan proporsi lega untuk posisi senior.",
  },
];

const DEFAULT_SECTIONS: CVSectionsConfig = {
  summary: true,
  skills: true,
  experience: true,
  projects: true,
  education: true,
  awards: true,
  organizations: true,
};

interface CVGeneratorProps {
  mode: "public" | "admin";
  lang?: "en" | "id";
  experiences?: WorkExperienceType["experiences"];
  projects?: ProjectsType["items"];
  skills?: string[];
  defaultName?: string;
}

function TemplateSchematic({ id, active }: { id: CVTemplateId; active: boolean }) {
  const accent = active ? "bg-primary" : "bg-muted-foreground/40";
  const line = "bg-muted-foreground/25";

  if (id === "modern-sidebar") {
    return (
      <div
        aria-hidden="true"
        className="w-12 h-16 rounded border border-border bg-background overflow-hidden flex shrink-0"
      >
        <div className="w-4 bg-foreground/90 p-1 flex flex-col gap-1">
          <div className="h-1 w-full bg-primary rounded-xs" />
          <div className="h-0.5 w-2 bg-background/40" />
          <div className="h-0.5 w-2 bg-background/40" />
          <div className="h-0.5 w-1.5 bg-background/40 mt-1" />
        </div>
        <div className="flex-1 p-1.5 flex flex-col gap-1">
          <div className={`h-1 w-5 ${accent}`} />
          <div className={`h-0.5 w-full ${line}`} />
          <div className={`h-0.5 w-4/5 ${line}`} />
          <div className={`h-1 w-4 mt-1 ${accent}`} />
          <div className={`h-0.5 w-full ${line}`} />
        </div>
      </div>
    );
  }

  if (id === "executive") {
    return (
      <div
        aria-hidden="true"
        className="w-12 h-16 rounded border border-border bg-background p-1.5 flex flex-col items-center gap-1 shrink-0"
      >
        <div className="h-1.5 w-7 bg-foreground/80" />
        <div className={`h-0.5 w-5 ${line}`} />
        <div className={`h-0.5 w-full ${accent} my-0.5`} />
        <div className="w-full flex flex-col gap-1 mt-0.5">
          <div className={`h-0.5 w-4 ${line}`} />
          <div className={`h-0.5 w-full ${line}`} />
          <div className={`h-0.5 w-5/6 ${line}`} />
          <div className={`h-0.5 w-4 mt-1 ${line}`} />
          <div className={`h-0.5 w-full ${line}`} />
        </div>
      </div>
    );
  }

  // ats-clean
  return (
    <div
      aria-hidden="true"
      className="w-12 h-16 rounded border border-border bg-background p-1.5 flex flex-col gap-1 shrink-0"
    >
      <div className="h-1.5 w-7 bg-foreground/80" />
      <div className={`h-0.5 w-full ${accent}`} />
      <div className={`h-0.5 w-5 mt-0.5 ${line}`} />
      <div className={`h-0.5 w-full ${line}`} />
      <div className={`h-0.5 w-5/6 ${line}`} />
      <div className={`h-0.5 w-5 mt-1 ${line}`} />
      <div className={`h-0.5 w-full ${line}`} />
      <div className={`h-0.5 w-4/5 ${line}`} />
    </div>
  );
}

export default function CVGenerator({
  mode,
  lang: initialLang = "en",
  experiences = [],
  projects = [],
  skills = [],
  defaultName = "Ibnu Adam",
}: CVGeneratorProps) {
  const [template, setTemplate] = useState<CVTemplateId>("ats-clean");
  const [cvLang, setCvLang] = useState<"en" | "id">(initialLang);
  const [sections, setSections] = useState<CVSectionsConfig>(DEFAULT_SECTIONS);
  const [selectedExp, setSelectedExp] = useState<number[]>([]);
  const [selectedProj, setSelectedProj] = useState<number[]>([]);
  const [selectedSkills, setSelectedSkills] = useState<string[]>([]);
  const [headlineOverride, setHeadlineOverride] = useState("");
  const [summaryOverride, setSummaryOverride] = useState("");
  const [location, setLocation] = useState("Jakarta, Indonesia");
  const [website, setWebsite] = useState("");
  const [showCustomize, setShowCustomize] = useState(mode === "admin");

  const [pdfUrl, setPdfUrl] = useState<string | null>(null);
  const [generating, setGenerating] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  // Admin presets state
  const [presets, setPresets] = useState<CVPreset[]>([]);
  const [presetsLoading, setPresetsLoading] = useState(false);
  const [presetName, setPresetName] = useState("");
  const [presetRoleTag, setPresetRoleTag] = useState("");
  const [savingPreset, setSavingPreset] = useState(false);

  const prevUrlRef = useRef<string | null>(null);

  useEffect(() => {
    setCvLang(initialLang);
  }, [initialLang]);

  useEffect(() => {
    return () => {
      if (prevUrlRef.current) {
        URL.revokeObjectURL(prevUrlRef.current);
      }
    };
  }, []);

  const buildPayload = useCallback((): CVConfigPayload => {
    return {
      template,
      lang: cvLang,
      headlineOverride: headlineOverride.trim() || undefined,
      summaryOverride: summaryOverride.trim() || undefined,
      location: location.trim() || undefined,
      website: website.trim() || undefined,
      sections,
      selectedExperiences: selectedExp.length > 0 ? selectedExp : undefined,
      selectedProjects: selectedProj.length > 0 ? selectedProj : undefined,
      selectedSkills: selectedSkills.length > 0 ? selectedSkills : undefined,
    };
  }, [
    template,
    cvLang,
    headlineOverride,
    summaryOverride,
    location,
    website,
    sections,
    selectedExp,
    selectedProj,
    selectedSkills,
  ]);

  const generatePreview = useCallback(
    async (downloadAfter = false) => {
      setGenerating(true);
      setErrorMsg(null);
      try {
        const payload = buildPayload();
        const res = await fetch("/api/cv/generate", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        });

        if (!res.ok) {
          const errBody = await res.json().catch(() => ({}));
          throw new Error(
            errBody?.error ||
              (cvLang === "id"
                ? "Gagal membuat PDF. Pastikan backend Go Fiber aktif."
                : "Failed to generate PDF. Make sure the Go Fiber backend is running.")
          );
        }

        const blob = await res.blob();
        const nextUrl = URL.createObjectURL(blob);

        if (prevUrlRef.current) {
          URL.revokeObjectURL(prevUrlRef.current);
        }
        prevUrlRef.current = nextUrl;
        setPdfUrl(nextUrl);

        if (downloadAfter) {
          const safeName = defaultName.trim().replace(/\s+/g, "_") || "CV";
          const link = document.createElement("a");
          link.href = nextUrl;
          link.download = `${safeName}_CV_${template}_${cvLang.toUpperCase()}.pdf`;
          document.body.appendChild(link);
          link.click();
          document.body.removeChild(link);
          toast.success(
            cvLang === "id" ? "PDF CV berhasil diunduh." : "CV PDF downloaded."
          );
        }
      } catch (err) {
        const msg =
          err instanceof Error ? err.message : "Failed to generate PDF";
        setErrorMsg(msg);
        toast.error(msg);
      } finally {
        setGenerating(false);
      }
    },
    [buildPayload, cvLang, defaultName, template]
  );

  // Admin: fetch saved presets
  const fetchPresets = useCallback(async () => {
    if (mode !== "admin") return;
    setPresetsLoading(true);
    try {
      const res = await fetch("/api/cv/presets", { credentials: "include" });
      if (res.ok) {
        const data = await res.json();
        setPresets(Array.isArray(data) ? data : []);
      }
    } catch {
      // Ignore silent load errors; empty state handles it
    } finally {
      setPresetsLoading(false);
    }
  }, [mode]);

  useEffect(() => {
    if (mode === "admin") {
      fetchPresets();
    }
  }, [mode, fetchPresets]);

  const handleSavePreset = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!presetName.trim()) {
      toast.error("Preset name is required");
      return;
    }
    setSavingPreset(true);
    try {
      const res = await fetch("/api/cv/presets", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        body: JSON.stringify({
          name: presetName.trim(),
          roleTag: presetRoleTag.trim() || undefined,
          config: buildPayload(),
        }),
      });
      if (!res.ok) {
        throw new Error("Failed to save preset");
      }
      const created: CVPreset = await res.json();
      setPresets((prev) => [created, ...prev]);
      setPresetName("");
      setPresetRoleTag("");
      toast.success("Preset saved");
    } catch {
      toast.error("Could not save preset");
    } finally {
      setSavingPreset(false);
    }
  };

  const handleDeletePreset = async (id: string) => {
    try {
      const res = await fetch(`/api/cv/presets?id=${encodeURIComponent(id)}`, {
        method: "DELETE",
        credentials: "include",
      });
      if (res.ok) {
        setPresets((prev) => prev.filter((p) => p.id !== id));
        toast.success("Preset deleted");
      } else {
        toast.error("Failed to delete preset");
      }
    } catch {
      toast.error("Failed to delete preset");
    }
  };

  const handleTogglePublicPreset = async (preset: CVPreset) => {
    const id = preset.isPublic ? "" : preset.id;
    try {
      const res = await fetch("/api/cv/presets/public", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        body: JSON.stringify({ id }),
      });
      if (!res.ok) throw new Error();
      setPresets((prev) => prev.map((p) => ({ ...p, isPublic: p.id === id })));
      toast.success(
        id ? `Landing page download now uses "${preset.name}"` : "Landing page download reset to the full CV"
      );
    } catch {
      toast.error("Could not update landing page download");
    }
  };

  const applyPreset = (preset: CVPreset) => {
    const cfg = preset.config;
    setTemplate((cfg.template as CVTemplateId) || "ats-clean");
    setCvLang(cfg.lang === "id" ? "id" : "en");
    setSections(cfg.sections || DEFAULT_SECTIONS);
    setSelectedExp(cfg.selectedExperiences || []);
    setSelectedProj(cfg.selectedProjects || []);
    setSelectedSkills(cfg.selectedSkills || []);
    setHeadlineOverride(cfg.headlineOverride || "");
    setSummaryOverride(cfg.summaryOverride || "");
    setLocation(cfg.location || "Jakarta, Indonesia");
    setWebsite(cfg.website || "");
    toast.success(`Loaded preset: ${preset.name}`);
  };

  const toggleSection = (key: keyof CVSectionsConfig) => {
    setSections((prev) => ({ ...prev, [key]: !prev[key] }));
  };

  const toggleIndex = (
    idx: number,
    list: number[],
    setter: React.Dispatch<React.SetStateAction<number[]>>
  ) => {
    setter(list.includes(idx) ? list.filter((i) => i !== idx) : [...list, idx]);
  };

  const toggleSkill = (skill: string) => {
    setSelectedSkills((prev) =>
      prev.includes(skill) ? prev.filter((s) => s !== skill) : [...prev, skill]
    );
  };

  const sectionLabels: Array<{ key: keyof CVSectionsConfig; label: string }> = [
    { key: "summary", label: cvLang === "id" ? "Ringkasan" : "Summary" },
    { key: "skills", label: cvLang === "id" ? "Keahlian" : "Skills" },
    { key: "experience", label: cvLang === "id" ? "Pengalaman" : "Experience" },
    { key: "projects", label: cvLang === "id" ? "Proyek" : "Projects" },
    { key: "education", label: cvLang === "id" ? "Pendidikan" : "Education" },
    { key: "awards", label: cvLang === "id" ? "Penghargaan" : "Awards" },
    { key: "organizations", label: cvLang === "id" ? "Organisasi" : "Organizations" },
  ];

  const content = (
    <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
      {/* Left Controls Panel */}
      <div className="lg:col-span-5 space-y-5 min-w-0">
        {/* Admin Saved Presets Bar */}
        {mode === "admin" && (
          <div className="rounded-xl border border-border bg-card p-4 space-y-3">
            <div className="flex items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <Bookmark className="w-4 h-4 text-primary" />
                <h3 className="text-sm font-semibold text-foreground">
                  Saved Presets
                </h3>
              </div>
              <span className="text-xs font-mono text-muted-foreground">
                {presets.length} saved
              </span>
            </div>

            {presetsLoading ? (
              <div className="flex items-center gap-2 text-xs text-muted-foreground py-2">
                <Loader2 className="w-3.5 h-3.5 animate-spin" />
                <span>Loading saved presets...</span>
              </div>
            ) : presets.length === 0 ? (
              <p className="text-xs text-muted-foreground">
                No presets yet. Configure a template below and save it for one-click reuse.
              </p>
            ) : null}
            {!presetsLoading && presets.length > 0 && (
              <p className="text-xs text-muted-foreground">
                {presets.find((p) => p.isPublic)
                  ? `Landing page "Download CV" uses: ${presets.find((p) => p.isPublic)!.name}`
                  : "Landing page \"Download CV\" includes every section. Click the download icon on a preset to use it instead."}
              </p>
            )}
            {presetsLoading || presets.length === 0 ? null : (
              <div className="flex flex-wrap gap-2">
                {presets.map((preset) => (
                  <div
                    key={preset.id}
                    className={`inline-flex items-center rounded-lg border bg-secondary overflow-hidden ${
                      preset.isPublic ? "border-primary" : "border-border"
                    }`}
                  >
                    <button
                      type="button"
                      onClick={() => applyPreset(preset)}
                      className="min-h-[36px] px-3 py-1.5 text-xs font-medium text-foreground hover:bg-accent transition-colors text-left"
                    >
                      {preset.name}
                      {preset.roleTag ? (
                        <span className="ml-1.5 font-mono text-[10px] text-muted-foreground">
                          ({preset.roleTag})
                        </span>
                      ) : null}
                    </button>
                    <button
                      type="button"
                      onClick={() => handleTogglePublicPreset(preset)}
                      className={`min-h-[36px] px-2 border-l border-border transition-colors ${
                        preset.isPublic ? "text-primary" : "text-muted-foreground hover:text-foreground"
                      }`}
                      aria-pressed={!!preset.isPublic}
                      aria-label={`Use ${preset.name} for the landing page CV download`}
                      title={preset.isPublic ? "Used for the landing page download (click to unset)" : "Use for the landing page download"}
                    >
                      <Download className="w-3.5 h-3.5" />
                    </button>
                    <button
                      type="button"
                      onClick={() => handleDeletePreset(preset.id)}
                      className="min-h-[36px] px-2 text-muted-foreground hover:text-destructive border-l border-border transition-colors"
                      aria-label={`Delete preset ${preset.name}`}
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </div>
                ))}
              </div>
            )}

            <form onSubmit={handleSavePreset} className="pt-2 border-t border-border flex flex-col sm:flex-row gap-2">
              <Input
                value={presetName}
                onChange={(e) => setPresetName(e.target.value)}
                placeholder="Preset name (e.g. Backend Go)"
                className="h-10 text-xs"
              />
              <Input
                value={presetRoleTag}
                onChange={(e) => setPresetRoleTag(e.target.value)}
                placeholder="Role tag (optional)"
                className="h-10 text-xs sm:w-36"
              />
              <Button
                type="submit"
                size="sm"
                variant="outline"
                disabled={savingPreset}
                className="h-10 shrink-0"
              >
                {savingPreset ? (
                  <Loader2 className="w-3.5 h-3.5 animate-spin" />
                ) : (
                  "Save Preset"
                )}
              </Button>
            </form>
          </div>
        )}

        {/* 1. Template Picker */}
        <div className="rounded-xl border border-border bg-card p-4 sm:p-5 space-y-3">
          <div className="flex items-center justify-between gap-2">
            <h3 className="text-sm font-semibold text-foreground">
              {cvLang === "id" ? "Pilih Template" : "Template Style"}
            </h3>
            <div className="inline-flex rounded-lg border border-border bg-secondary p-0.5">
              {(["en", "id"] as const).map((code) => (
                <button
                  key={code}
                  type="button"
                  onClick={() => setCvLang(code)}
                  className={`min-h-[34px] px-3 rounded-md text-xs font-mono font-semibold transition-colors ${
                    cvLang === code
                      ? "bg-primary text-primary-foreground"
                      : "text-muted-foreground hover:text-foreground"
                  }`}
                >
                  {code.toUpperCase()}
                </button>
              ))}
            </div>
          </div>

          <div className="grid grid-cols-1 gap-2.5">
            {TEMPLATES.map((tpl) => {
              const isSelected = template === tpl.id;
              return (
                <button
                  key={tpl.id}
                  type="button"
                  onClick={() => setTemplate(tpl.id)}
                  aria-pressed={isSelected}
                  className={`w-full text-left p-3 rounded-lg border transition-colors flex items-start gap-3 min-h-[44px] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary ${
                    isSelected
                      ? "border-primary bg-secondary"
                      : "border-border bg-background hover:bg-secondary/60"
                  }`}
                >
                  <TemplateSchematic id={tpl.id} active={isSelected} />
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-2 flex-wrap">
                      <span className="text-sm font-semibold text-foreground">
                        {tpl.name}
                      </span>
                      {tpl.recommended && (
                        <span className="text-[10px] font-mono px-1.5 py-0.5 rounded border border-border bg-card text-foreground">
                          Default
                        </span>
                      )}
                    </div>
                    <p className="text-xs text-muted-foreground mt-1 leading-relaxed">
                      {cvLang === "id" ? tpl.descriptionId : tpl.descriptionEn}
                    </p>
                  </div>
                  <div
                    className={`w-5 h-5 rounded-full border flex items-center justify-center shrink-0 mt-0.5 ${
                      isSelected
                        ? "border-primary bg-primary text-primary-foreground"
                        : "border-border"
                    }`}
                  >
                    {isSelected && <Check className="w-3 h-3" />}
                  </div>
                </button>
              );
            })}
          </div>
        </div>

        {/* 2. Section Visibility Toggles */}
        <div className="rounded-xl border border-border bg-card p-4 sm:p-5 space-y-3">
          <h3 className="text-sm font-semibold text-foreground">
            {cvLang === "id" ? "Bagian yang Ditampilkan" : "Included Sections"}
          </h3>
          <div className="flex flex-wrap gap-2">
            {sectionLabels.map(({ key, label }) => {
              const active = sections[key];
              return (
                <button
                  key={key}
                  type="button"
                  onClick={() => toggleSection(key)}
                  aria-pressed={active}
                  className={`min-h-[40px] px-3 py-1.5 rounded-lg border text-xs font-medium transition-colors inline-flex items-center gap-1.5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary ${
                    active
                      ? "border-primary bg-secondary text-foreground"
                      : "border-border bg-background text-muted-foreground hover:text-foreground"
                  }`}
                >
                  <span
                    className={`w-3.5 h-3.5 rounded-xs border flex items-center justify-center ${
                      active
                        ? "border-primary bg-primary text-primary-foreground"
                        : "border-muted-foreground/40"
                    }`}
                  >
                    {active && <Check className="w-2.5 h-2.5" />}
                  </span>
                  <span>{label}</span>
                </button>
              );
            })}
          </div>
        </div>

        {/* 3. Advanced Tailoring (Optional Overrides & Item Filters) */}
        <div className="rounded-xl border border-border bg-card overflow-hidden">
          <button
            type="button"
            onClick={() => setShowCustomize((prev) => !prev)}
            className="w-full min-h-[48px] px-4 sm:px-5 py-3 flex items-center justify-between text-left hover:bg-secondary/60 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
            aria-expanded={showCustomize}
          >
            <span className="inline-flex items-center gap-2 text-sm font-semibold text-foreground">
              <SlidersHorizontal className="w-4 h-4 text-muted-foreground" />
              {cvLang === "id"
                ? "Kustomisasi Isi & Filter Role"
                : "Tailor Content & Role Filter"}
            </span>
            {showCustomize ? (
              <ChevronUp className="w-4 h-4 text-muted-foreground" />
            ) : (
              <ChevronDown className="w-4 h-4 text-muted-foreground" />
            )}
          </button>

          {showCustomize && (
            <div className="p-4 sm:p-5 pt-2 border-t border-border space-y-4">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div className="space-y-1.5">
                  <Label htmlFor={`cv-headline-${mode}`} className="text-xs">
                    {cvLang === "id" ? "Headline Khusus" : "Custom Headline"}
                  </Label>
                  <Input
                    id={`cv-headline-${mode}`}
                    value={headlineOverride}
                    onChange={(e) => setHeadlineOverride(e.target.value)}
                    placeholder="Frontend Engineer | Core Systems"
                    className="h-10 text-xs"
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor={`cv-location-${mode}`} className="text-xs">
                    {cvLang === "id" ? "Lokasi" : "Location"}
                  </Label>
                  <Input
                    id={`cv-location-${mode}`}
                    value={location}
                    onChange={(e) => setLocation(e.target.value)}
                    placeholder="Jakarta, Indonesia"
                    className="h-10 text-xs"
                  />
                </div>
              </div>

              <div className="space-y-1.5">
                <Label htmlFor={`cv-website-${mode}`} className="text-xs">
                  {cvLang === "id" ? "Website / Portfolio URL" : "Website / Portfolio URL"}
                </Label>
                <Input
                  id={`cv-website-${mode}`}
                  value={website}
                  onChange={(e) => setWebsite(e.target.value)}
                  placeholder="https://your-domain.com"
                  className="h-10 text-xs"
                />
              </div>

              <div className="space-y-1.5">
                <Label htmlFor={`cv-summary-${mode}`} className="text-xs">
                  {cvLang === "id"
                    ? "Override Ringkasan (kosongkan untuk default CMS)"
                    : "Summary Override (leave blank for CMS default)"}
                </Label>
                <Textarea
                  id={`cv-summary-${mode}`}
                  value={summaryOverride}
                  onChange={(e) => setSummaryOverride(e.target.value)}
                  rows={3}
                  placeholder={
                    cvLang === "id"
                      ? "Tulis ringkasan singkat khusus untuk posisi yang dilamar..."
                      : "Write a focused summary tailored for a specific role..."
                  }
                  className="text-xs resize-none"
                />
              </div>

              {experiences.length > 0 && (
                <div className="space-y-2">
                  <p className="text-xs font-medium text-foreground">
                    {cvLang === "id"
                      ? "Filter Pengalaman (kosong = semua)"
                      : "Filter Experience (none selected = all)"}
                  </p>
                  <div className="flex flex-wrap gap-1.5">
                    {experiences.map((exp, idx) => {
                      const active = selectedExp.includes(idx);
                      return (
                        <button
                          key={`${exp.company}-${idx}`}
                          type="button"
                          onClick={() => toggleIndex(idx, selectedExp, setSelectedExp)}
                          className={`min-h-[34px] px-2.5 py-1 rounded-md border text-xs transition-colors ${
                            active
                              ? "border-primary bg-secondary text-foreground font-medium"
                              : "border-border bg-background text-muted-foreground hover:text-foreground"
                          }`}
                        >
                          {exp.company}
                        </button>
                      );
                    })}
                  </div>
                </div>
              )}

              {projects.length > 0 && (
                <div className="space-y-2">
                  <p className="text-xs font-medium text-foreground">
                    {cvLang === "id"
                      ? "Filter Proyek (kosong = semua)"
                      : "Filter Projects (none selected = all)"}
                  </p>
                  <div className="flex flex-wrap gap-1.5">
                    {projects.map((proj, idx) => {
                      const active = selectedProj.includes(idx);
                      return (
                        <button
                          key={`${proj.title}-${idx}`}
                          type="button"
                          onClick={() => toggleIndex(idx, selectedProj, setSelectedProj)}
                          className={`min-h-[34px] px-2.5 py-1 rounded-md border text-xs transition-colors ${
                            active
                              ? "border-primary bg-secondary text-foreground font-medium"
                              : "border-border bg-background text-muted-foreground hover:text-foreground"
                          }`}
                        >
                          {proj.title}
                        </button>
                      );
                    })}
                  </div>
                </div>
              )}

              {skills.length > 0 && (
                <div className="space-y-2">
                  <p className="text-xs font-medium text-foreground">
                    {cvLang === "id"
                      ? "Filter Keahlian (kosong = semua)"
                      : "Filter Skills (none selected = all)"}
                  </p>
                  <div className="flex flex-wrap gap-1.5">
                    {skills.map((skill) => {
                      const active = selectedSkills.includes(skill);
                      return (
                        <button
                          key={skill}
                          type="button"
                          onClick={() => toggleSkill(skill)}
                          className={`min-h-[32px] px-2.5 py-1 rounded-md border text-xs font-mono transition-colors ${
                            active
                              ? "border-primary bg-secondary text-foreground font-medium"
                              : "border-border bg-background text-muted-foreground hover:text-foreground"
                          }`}
                        >
                          {skill}
                        </button>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>
          )}
        </div>

        {/* Action Buttons */}
        <div className="flex flex-col sm:flex-row gap-3">
          <Button
            type="button"
            size="lg"
            onClick={() => generatePreview(true)}
            disabled={generating}
            className="flex-1 min-h-[46px] rounded-lg font-semibold"
          >
            {generating ? (
              <Loader2 className="w-4 h-4 mr-2 animate-spin" />
            ) : (
              <Download className="w-4 h-4 mr-2" />
            )}
            {generating
              ? cvLang === "id"
                ? "Membuat PDF..."
                : "Generating PDF..."
              : cvLang === "id"
              ? "Unduh PDF CV"
              : "Download CV PDF"}
          </Button>
          <Button
            type="button"
            variant="outline"
            size="lg"
            onClick={() => generatePreview(false)}
            disabled={generating}
            className="min-h-[46px] rounded-lg font-medium border-border"
          >
            <RefreshCw className={`w-4 h-4 mr-2 ${generating ? "animate-spin" : ""}`} />
            {cvLang === "id" ? "Pratinjau" : "Preview"}
          </Button>
        </div>
      </div>

      {/* Right Live PDF Preview Panel */}
      <div className="lg:col-span-7 min-w-0">
        <div className="rounded-xl border border-border bg-card overflow-hidden flex flex-col">
          <div className="px-4 py-3 border-b border-border bg-secondary flex items-center justify-between gap-2 flex-wrap">
            <div className="flex items-center gap-2">
              <FileText className="w-4 h-4 text-primary" />
              <span className="text-xs font-mono font-semibold text-foreground">
                {TEMPLATES.find((t) => t.id === template)?.name} ({cvLang.toUpperCase()})
              </span>
            </div>
            {pdfUrl && (
              <a
                href={pdfUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1.5 text-xs font-mono text-muted-foreground hover:text-foreground min-h-[36px] px-2 rounded-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
              >
                <span>{cvLang === "id" ? "Buka Tab Baru" : "Open in New Tab"}</span>
                <ExternalLink className="w-3.5 h-3.5" />
              </a>
            )}
          </div>

          <div className="relative bg-background min-h-[420px] lg:min-h-[680px] flex items-center justify-center">
            {generating ? (
              <div className="flex flex-col items-center gap-3 p-8 text-center">
                <Loader2 className="w-7 h-7 animate-spin text-primary" />
                <p className="text-sm font-medium text-foreground">
                  {cvLang === "id"
                    ? "Menyusun dokumen PDF dari data CMS..."
                    : "Rendering PDF document from live CMS data..."}
                </p>
              </div>
            ) : errorMsg ? (
              <div className="flex flex-col items-center gap-3 p-8 text-center max-w-md">
                <AlertCircle className="w-7 h-7 text-destructive" />
                <p className="text-sm font-semibold text-foreground">
                  {cvLang === "id" ? "Gagal memuat pratinjau PDF" : "Could not load PDF preview"}
                </p>
                <p className="text-xs text-muted-foreground leading-relaxed">
                  {errorMsg}
                </p>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => generatePreview(false)}
                  className="mt-1 min-h-[40px]"
                >
                  {cvLang === "id" ? "Coba Lagi" : "Retry"}
                </Button>
              </div>
            ) : pdfUrl ? (
              <iframe
                src={pdfUrl}
                title="Generated CV PDF Preview"
                className="w-full h-[460px] lg:h-[680px] border-0"
              />
            ) : (
              <div className="flex flex-col items-center gap-3 p-8 text-center max-w-sm">
                <FileText className="w-8 h-8 text-muted-foreground" />
                <p className="text-sm font-semibold text-foreground">
                  {cvLang === "id"
                    ? "Siap membuat PDF CV"
                    : "Ready to generate CV PDF"}
                </p>
                <p className="text-xs text-muted-foreground leading-relaxed">
                  {cvLang === "id"
                    ? "Pilih template dan bahasa di sebelah kiri, lalu klik Pratinjau atau Unduh PDF CV."
                    : "Pick a template and language on the left, then click Preview or Download CV PDF."}
                </p>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => generatePreview(false)}
                  className="mt-2 min-h-[44px]"
                >
                  {cvLang === "id" ? "Muat Pratinjau Sekarang" : "Generate Live Preview"}
                </Button>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );

  if (mode === "admin") {
    return content;
  }

  return (
    <section
      id="cv-generator"
      className="slide-section snap-start relative py-16 sm:py-24 px-4 sm:px-6 border-t border-border"
      aria-label="CV Generator"
    >
      <div className="max-w-6xl mx-auto w-full space-y-8">
        <div className="flex flex-col md:flex-row md:items-end justify-between gap-4">
          <div className="max-w-2xl">
            <p className="text-xs font-mono text-primary font-semibold uppercase tracking-wider mb-2">
              {cvLang === "id" ? "Generator CV Langsung" : "Live CV Builder"}
            </p>
            <h2 className="text-2xl sm:text-4xl font-bold tracking-tight text-foreground">
              {cvLang === "id"
                ? "Buat & Unduh CV Sesuai Kebutuhan."
                : "Generate & Download a Tailored CV."}
            </h2>
            <p className="mt-2.5 text-sm sm:text-base text-muted-foreground leading-relaxed">
              {cvLang === "id"
                ? "Seluruh data diambil langsung dari profil ini. Pilih template ATS Clean, Modern Sidebar, atau Executive, atur bahasa, lalu unduh PDF instan."
                : "Built directly from this live portfolio data. Switch between ATS Clean, Modern Sidebar, or Executive templates, filter sections, and download a clean PDF."}
            </p>
          </div>
          <a
            href={`/api/cv/download?template=${template}&lang=${cvLang}`}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center justify-center gap-2 min-h-[44px] px-4 rounded-lg border border-border bg-secondary hover:bg-accent text-xs font-mono font-medium text-foreground transition-colors shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
          >
            <Download className="w-3.5 h-3.5" />
            <span>
              {cvLang === "id" ? "Unduh Cepat (ATS Default)" : "Quick Download (ATS Default)"}
            </span>
          </a>
        </div>

        {content}
      </div>
    </section>
  );
}
