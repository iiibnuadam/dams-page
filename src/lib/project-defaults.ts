export interface ProjectItem {
  title: string;
  description: string;
  technologies: string[];
  link?: string;
  github?: string;
  category?: string;
  role?: string;
  impactMetric?: string;
  architectureNotes?: string[];
}

export const PROJECT_CATEGORIES = [
  { id: "all", label: "All Projects" },
  { id: "Enterprise & Cloud", label: "Enterprise & Cloud" },
  { id: "Product & SaaS", label: "Product & SaaS" },
  { id: "Consumer & Web", label: "Consumer & Web" },
  { id: "Design Systems & Tools", label: "Design Systems & Tools" },
] as const;

// Shown when the CMS has no projects, and used to fill category/role/impact/notes
// for CMS items (matched by title) that do not set them yet.
export const PROJECT_DEFAULTS: ProjectItem[] = [
  {
    title: "BimbelKu",
    description:
      "Platform manajemen operasional bimbingan belajar modern. Didukung arsitektur backend Go dan PostgreSQL, mengotomasi presensi foto kamera, jadwal kelas (privat & reguler), 3 skema tagihan SPP, kalkulasi honor tentor, hingga invoice WhatsApp instan.",
    technologies: ["Go", "PostgreSQL", "React", "TypeScript", "Tailwind CSS", "TanStack Router"],
    link: "https://bimbelku.web.id",
    category: "Product & SaaS",
    role: "Founder & Lead Architect",
    impactMetric: "Live EdTech SaaS Platform",
    architectureNotes: [
      "Dibangun dengan backend Go (Golang) REST API dan database PostgreSQL untuk keandalan transaksi multi-cabang.",
      "Dirancang khusus untuk alur operasional bimbel: manajemen jadwal terintegrasi, kuota sesi privat, dan deteksi bentrok ruang.",
      "Presensi live berbasis kamera dan jurnal perkembangan materi siswa tersimpan rapi tiap pertemuan.",
      "Automasi 3 skema penagihan SPP (bulanan, paket sesi, per pertemuan) dengan invoice dan reminder 1-klik ke WhatsApp orang tua.",
      "Perhitungan honor tentor otomatis berbasis absensi valid dan rekapitulasi laba rugi operasional.",
    ],
  },
  {
    title: "SPRINT Pegadaian",
    description:
      "Platform operasional dan administrasi cabang berbasis arsitektur micro-frontend di PT. Pegadaian untuk alur kerja transaksi, manajemen operasional, serta otomasi layanan kantor cabang seluruh Indonesia.",
    technologies: ["Micro-Frontends", "Module Federation", "Vue 3", "TypeScript", "PWA"],
    link: "https://sprint.pegadaian.co.id/",
    category: "Enterprise & Cloud",
    role: "Core Developer",
    impactMetric: "Pegadaian Enterprise Operations",
    architectureNotes: [
      "Dibangun dengan arsitektur micro-frontend modular menggunakan Vite Module Federation dan Vue 3.",
      "Mendukung kapabilitas Progressive Web App (PWA) untuk keandalan akses operasional cabang.",
      "Terintegrasi dengan core service, autentikasi terpusat, dan alur transaksi bisnis PT. Pegadaian.",
    ],
  },
  {
    title: "Pegadaian Kita",
    description:
      "Portal ekosistem internal enterprise PT. Pegadaian berbasis micro-frontend, menyatukan Single Sign-On (SSO), modul operasional multi-squad, dan pusat layanan terpadu insan Pegadaian.",
    technologies: ["Micro-Frontends", "Module Federation", "Vue.js", "TypeScript", "REST API"],
    link: "https://kita.pegadaian.co.id/",
    category: "Enterprise & Cloud",
    role: "Core Developer",
    impactMetric: "Pegadaian Internal Ecosystem Portal",
    architectureNotes: [
      "Arsitektur micro-frontend enterprise berbasis Module Federation untuk integrasi dinamis antar-squad dan layanan internal.",
      "Menyediakan integrasi Single Sign-On (SSO) dan akses terpusat ke berbagai layanan internal Pegadaian.",
      "Dashboard responsif untuk pengumuman korporat, administrasi pegawai, dan pemantauan operasional.",
    ],
  },
  {
    title: "UNU Yogyakarta Web Portal",
    description:
      "Portal web resmi Universitas Nahdlatul Ulama Yogyakarta yang menyajikan informasi akademik, direktori fakultas, program unggulan, dan penerimaan mahasiswa baru dengan performa tinggi.",
    technologies: ["Nuxt 3", "Vue 3", "TypeScript", "Tailwind CSS", "SSR"],
    link: "https://www.unu-jogja.ac.id/",
    category: "Consumer & Web",
    role: "Frontend Engineer",
    impactMetric: "Higher Education Digital Portal",
    architectureNotes: [
      "Dibangun dengan arsitektur Server-Side Rendering (SSR) Nuxt 3 dan Vue 3 untuk optimalisasi SEO dan Core Web Vitals.",
      "Antarmuka responsif modern dengan transisi animasi halus dan navigasi terstruktur untuk civitas akademika.",
      "Optimalisasi caching aset statis dan performa rendering untuk melayani ribuan civitas akademika.",
    ],
  },
  {
    title: "Program Orang Tua Asuh UNU Jogja",
    description:
      "Platform filantropi dan sponsorship program Orang Tua Asuh UNU Yogyakarta untuk menghubungkan donatur dengan mahasiswa berprestasi dari keluarga prasejahtera.",
    technologies: ["Nuxt 3", "Vue 3", "TypeScript", "Tailwind CSS", "REST API"],
    link: "https://ota.unu-jogja.ac.id/",
    category: "Consumer & Web",
    role: "Frontend Engineer",
    impactMetric: "Student Scholarship Platform",
    architectureNotes: [
      "Merancang alur komitmen donasi dan sponsorship yang transparan dan intuitif menggunakan Nuxt 3 dan Tailwind CSS.",
      "Integrasi formulir pendaftaran orang tua asuh, pelaporan dampak beasiswa, dan profil mahasiswa asuh.",
      "Desain antarmuka mobile-first yang cepat dan mudah diakses oleh donatur dari berbagai kanal.",
    ],
  },
  {
    title: "My Pertamina PDS",
    description:
      "Platform pemesanan dan pengantaran bahan bakar on-demand Pertamina Delivery Service untuk kebutuhan konsumen maupun armada komersial.",
    technologies: ["Vue.js", "Nuxt 3", "TypeScript", "Tailwind CSS"],
    link: "https://pds.mypertamina.id/",
    category: "Enterprise & Cloud",
    role: "Frontend Engineer",
    impactMetric: "Commercial Fleet Dispatch",
    architectureNotes: [
      "Merancang alur checkout modular yang mendukung pesanan personal serta penjadwalan armada korporat skala besar.",
      "Integrasi penentuan lokasi interaktif dan kalkulasi rute pengiriman berlatensi rendah.",
      "Optimalisasi client-side caching untuk menjaga responsivitas cepat selama jam operasional puncak.",
    ],
  },
  {
    title: "Morpheme UI Design System",
    description:
      "Sistem desain enterprise komprehensif yang dikembangkan di GITS Indonesia. Menstandarkan komponen UI yang aksesibel, token desain, dan konsistensi antar-squad.",
    technologies: ["Vue 3", "TypeScript", "Tailwind CSS", "Storybook"],
    link: "https://github.com/iiibnuadam",
    category: "Design Systems & Tools",
    role: "Design System Author",
    impactMetric: "+30% Accelerated Squad Delivery",
    architectureNotes: [
      "Menulis 50+ komponen primitif UI yang modular dan aksesibel dengan prinsip atomic design.",
      "Menetapkan token desain terpadu untuk warna, tipografi, spacing, dan tema dark mode.",
      "Membangun dokumentasi Storybook dan automated testing untuk keandalan ekosistem desain.",
    ],
  },
  {
    title: "Lintasarta Cloudeka",
    description:
      "Platform layanan cloud enterprise yang menyediakan provisi komputasi, manajemen kuota sumber daya, dan dashboard penagihan.",
    technologies: ["Vue.js", "Nuxt.js", "Cloud Services", "TypeScript"],
    link: "https://www.cloudeka.id/",
    category: "Enterprise & Cloud",
    role: "Frontend Engineer",
    impactMetric: "Enterprise Cloud Infrastructure Portal",
    architectureNotes: [
      "Menyusun hierarki organisasi enterprise dan autentikasi multi-tenant yang aman.",
      "Mengembangkan visualisasi analitik penggunaan kuota dan modul invoice dengan pengetikan ketat TypeScript.",
    ],
  },
];

export function findProjectDefault(title?: string) {
  const t = (title || "").toLowerCase().trim();
  if (!t) return undefined;
  return PROJECT_DEFAULTS.find((bp) => {
    const b = bp.title.toLowerCase();
    return t.includes(b) || b.includes(t);
  });
}

type ProjectFields = Partial<ProjectItem>;

// Fills category/role/impact/notes the CMS left empty from the matching default (by title).
export function fillFromDefault<T extends ProjectFields>(p: T, title = p.title): T {
  const bp = findProjectDefault(title);
  if (!bp) return p;
  return {
    ...p,
    category: p.category || bp.category,
    role: p.role || bp.role,
    impactMetric: p.impactMetric || bp.impactMetric,
    architectureNotes: p.architectureNotes?.length ? p.architectureNotes : bp.architectureNotes,
  };
}

// Admin form prefill for stored items shaped { en: {...}, id: {...} }.
export function fillItemsFromDefaults(items: Array<{ en?: ProjectFields; id?: ProjectFields }> = []) {
  return items.map((item) => {
    const title = item.en?.title || item.id?.title;
    return {
      ...item,
      ...(item.en && { en: fillFromDefault(item.en, title) }),
      ...(item.id && { id: fillFromDefault(item.id, title) }),
    };
  });
}
