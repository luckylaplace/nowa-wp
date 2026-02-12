<div align="center">

<img src="build/appicon.png" alt="NovaWP Logo" width="120" height="120" style="border-radius: 20px;">

# NovaWP

### ⚡ Modern & Fast Local WordPress Development Environment

[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev)
[![Wails](https://img.shields.io/badge/Wails-v2-DF3333?style=for-the-badge&logo=webassembly&logoColor=white)](https://wails.io)
[![React](https://img.shields.io/badge/React-18-61DAFB?style=for-the-badge&logo=react&logoColor=black)](https://react.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-5-3178C6?style=for-the-badge&logo=typescript&logoColor=white)](https://typescriptlang.org)
[![License](https://img.shields.io/badge/License-MIT-A855F7?style=for-the-badge)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Windows-0078D6?style=for-the-badge&logo=windows&logoColor=white)](#)

---

**🇬🇧 [English](#-english)** · **🇹🇷 [Türkçe](#-türkçe)**

</div>

---

<!-- ==================== ENGLISH ==================== -->

# 🇬🇧 English

## 📖 What is NovaWP?

**NovaWP** is a modern, lightweight, and blazing-fast local WordPress development environment for Windows. Think of it as a **free, open-source alternative to LocalWP** — built with native desktop technologies for maximum performance.

Create WordPress sites in seconds, manage multiple projects, and develop locally with all the tools you need — **no Docker, no WAMP, no complexity.**

## ✨ Features

| Feature | Description |
|---------|-------------|
| 🚀 **One-Click WordPress** | Create fully configured WordPress sites in seconds |
| 🌐 **Custom `.local` Domains** | Each site gets its own domain (e.g., `mysite.local`) |
| 🔒 **SSL/HTTPS** | Auto-generated SSL certificates for every site |
| 🗂️ **Multi-Site Management** | Run and manage multiple WordPress sites simultaneously |
| 🔗 **Live Link Sharing** | Share your local site via Cloudflare Tunnel — no port forwarding |
| 📧 **Mail Catching** | Built-in MailHog captures all outgoing emails |
| 🗄️ **Database Manager** | Adminer included for visual database management |
| ⚙️ **PHP Configuration** | Easily adjust `memory_limit`, `upload_max_filesize`, etc. |
| 🐛 **Xdebug Support** | Toggle Xdebug on/off with a single click |
| 🌗 **Dark & Light Themes** | Beautiful UI with dark mode and light mode |
| 🌍 **Multi-Language** | English and Turkish interface support |
| 📋 **WP-CLI** | Built-in WP-CLI terminal for power users |
| 📝 **Real-time Logs** | View Nginx, PHP, and MariaDB logs in real-time |

## 📸 Screenshots

<div align="center">

### Dashboard — Dark Mode
<img src="docs/images/en/sites_dark.png" alt="NovaWP Dashboard Dark" width="100%">

### Dashboard — Light Mode
<img src="docs/images/en/sites_light.png" alt="NovaWP Dashboard Light" width="100%">

### Create New Site
<img src="docs/images/en/new_site_1.png" alt="Create New Site" width="100%">

### Settings
<img src="docs/images/en/settings.png" alt="Settings" width="100%">

</div>

## 🛠️ Tech Stack

```
├── Backend       → Go 1.24
├── Frontend      → React 18 + TypeScript + Vite
├── Desktop       → Wails v2 (native WebView)
├── Web Server    → Nginx
├── Database      → MariaDB 10.6
├── PHP           → PHP 8.2 (FastCGI)
├── Tunnel        → Cloudflare Tunnel (cloudflared)
├── Mail          → MailHog
└── SSL           → Self-signed certificates with custom Root CA
```

## 🚀 Quick Start

### Prerequisites

- **Windows 10/11** (64-bit)
- **Go 1.24+** — [Download](https://go.dev/dl/)
- **Node.js 18+** — [Download](https://nodejs.org/)
- **Wails CLI** — Install with:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```

### Installation

```bash
# 1. Clone the repository
git clone https://github.com/luckylaplace/nowa-wp.git
cd nowa-wp

# 2. Install frontend dependencies
cd frontend && npm install && cd ..

# 3. Run in development mode
wails dev

# 4. Build for production
wails build
```

### First Launch

1. Launch NovaWP — the **Setup Wizard** will automatically download all required binaries (PHP, Nginx, MariaDB, etc.)
2. Click **"+ New Site"** to create your first WordPress site
3. Follow the wizard: enter site name, choose project type, configure credentials
4. Click **Start** — your site is ready at `http://yoursite.local` 🎉

## 📁 Project Structure

```
nova_wp/
├── app.go                    # Main application (Wails bindings)
├── main.go                   # Entry point
├── internal/
│   ├── config/               # Project configuration management
│   ├── database/             # MariaDB service management
│   ├── hosts/                # Windows hosts file management
│   ├── logs/                 # Real-time log streaming
│   ├── platform/             # Platform-specific utilities
│   ├── ports/                # Port allocation & conflict detection
│   ├── project/              # Project lifecycle (create/delete/clone)
│   ├── service/              # Service orchestration (Nginx, PHP, etc.)
│   ├── ssl/                  # SSL certificate generation
│   └── templates/            # Starter site templates
├── frontend/                 # React + TypeScript frontend
│   └── src/
│       ├── components/       # UI components
│       ├── lib/              # Utilities & i18n
│       └── App.tsx           # Main application component
├── pkg/
│   └── downloader/           # Binary download manager
├── build/                    # Build assets (icons, manifests)
└── docs/                     # Documentation & screenshots
```

## 🤝 Contributing

Contributions are welcome! Here's how to get started:

1. **Fork** the repository
2. Create a **feature branch**: `git checkout -b feature/amazing-feature`
3. **Commit** your changes: `git commit -m 'feat: add amazing feature'`
4. **Push** to the branch: `git push origin feature/amazing-feature`
5. Open a **Pull Request**

## 📄 License

This project is licensed under the **MIT License** — see the [LICENSE](LICENSE) file for details.

---

<br>

<!-- ==================== TÜRKÇE ==================== -->

# 🇹🇷 Türkçe

## 📖 NovaWP Nedir?

**NovaWP**, Windows için modern, hafif ve son derece hızlı bir yerel WordPress geliştirme ortamıdır. **LocalWP'nin ücretsiz, açık kaynak alternatifi** olarak düşünebilirsiniz — maksimum performans için native masaüstü teknolojileriyle geliştirilmiştir.

Saniyeler içinde WordPress siteleri oluşturun, birden fazla projeyi yönetin ve ihtiyacınız olan tüm araçlarla yerel olarak geliştirin — **Docker yok, WAMP yok, karmaşıklık yok.**

## ✨ Özellikler

| Özellik | Açıklama |
|---------|----------|
| 🚀 **Tek Tıkla WordPress** | Saniyeler içinde tamamen yapılandırılmış WordPress siteleri oluşturun |
| 🌐 **Özel `.local` Alan Adları** | Her site kendi alan adını alır (ör. `sitead.local`) |
| 🔒 **SSL/HTTPS** | Her site için otomatik SSL sertifikaları |
| 🗂️ **Çoklu Site Yönetimi** | Birden fazla WordPress sitesini eş zamanlı çalıştırın |
| 🔗 **Canlı Link Paylaşımı** | Cloudflare Tunnel ile yerel sitenizi paylaşın — port yönlendirme gereksiz |
| 📧 **Mail Yakalama** | Giden tüm e-postaları yakalayan dahili MailHog |
| 🗄️ **Veritabanı Yöneticisi** | Görsel veritabanı yönetimi için Adminer dahil |
| ⚙️ **PHP Yapılandırması** | `memory_limit`, `upload_max_filesize` vb. kolayca ayarlayın |
| 🐛 **Xdebug Desteği** | Tek tıkla Xdebug'ı açın/kapatın |
| 🌗 **Karanlık & Aydınlık Tema** | Karanlık ve aydınlık mod destekli güzel arayüz |
| 🌍 **Çoklu Dil** | Türkçe ve İngilizce arayüz desteği |
| 📋 **WP-CLI** | İleri düzey kullanıcılar için dahili WP-CLI terminali |
| 📝 **Gerçek Zamanlı Loglar** | Nginx, PHP ve MariaDB loglarını canlı izleyin |

## 📸 Ekran Görüntüleri

<div align="center">

### Ana Sayfa — Karanlık Mod
<img src="docs/images/tr/Siteler_dark.png" alt="NovaWP Ana Sayfa Karanlık" width="100%">

### Ana Sayfa — Aydınlık Mod
<img src="docs/images/tr/Siteler_light.png" alt="NovaWP Ana Sayfa Aydınlık" width="100%">

### Site Detayı
<img src="docs/images/tr/site_detail.png" alt="Site Detayı" width="100%">

### Yeni Site Oluşturma
<img src="docs/images/tr/new_site_1.png" alt="Yeni Site Oluştur" width="100%">

### Ayarlar
<img src="docs/images/tr/settings.png" alt="Ayarlar" width="100%">

</div>

## 🛠️ Teknoloji Yığını

```
├── Backend       → Go 1.24
├── Frontend      → React 18 + TypeScript + Vite
├── Masaüstü      → Wails v2 (native WebView)
├── Web Sunucu    → Nginx
├── Veritabanı    → MariaDB 10.6
├── PHP           → PHP 8.2 (FastCGI)
├── Tünel         → Cloudflare Tunnel (cloudflared)
├── Mail          → MailHog
└── SSL           → Özel Root CA ile kendinden imzalı sertifikalar
```

## 🚀 Hızlı Başlangıç

### Gereksinimler

- **Windows 10/11** (64-bit)
- **Go 1.24+** — [İndir](https://go.dev/dl/)
- **Node.js 18+** — [İndir](https://nodejs.org/)
- **Wails CLI** — Aşağıdaki komutla yükleyin:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```

### Kurulum

```bash
# 1. Depoyu klonlayın
git clone https://github.com/luckylaplace/nowa-wp.git
cd nowa-wp

# 2. Frontend bağımlılıklarını yükleyin
cd frontend && npm install && cd ..

# 3. Geliştirme modunda çalıştırın
wails dev

# 4. Üretim için derleyin
wails build
```

### İlk Çalıştırma

1. NovaWP'yi başlatın — **Kurulum Sihirbazı** tüm gerekli bileşenleri (PHP, Nginx, MariaDB vb.) otomatik indirecektir
2. **"+ Yeni Site"** butonuna basarak ilk WordPress sitenizi oluşturun
3. Sihirbazı takip edin: site adı, proje tipi ve kimlik bilgilerini girin
4. **Başlat**'a tıklayın — siteniz `http://siteniz.local` adresinde hazır 🎉

## 📁 Proje Yapısı

```
nova_wp/
├── app.go                    # Ana uygulama (Wails bağlantıları)
├── main.go                   # Giriş noktası
├── internal/
│   ├── config/               # Proje yapılandırma yönetimi
│   ├── database/             # MariaDB servis yönetimi
│   ├── hosts/                # Windows hosts dosyası yönetimi
│   ├── logs/                 # Gerçek zamanlı log akışı
│   ├── platform/             # Platform-özel yardımcılar
│   ├── ports/                # Port tahsisi ve çakışma tespiti
│   ├── project/              # Proje yaşam döngüsü (oluştur/sil/kopyala)
│   ├── service/              # Servis orkestrasyonu (Nginx, PHP vb.)
│   ├── ssl/                  # SSL sertifika üretimi
│   └── templates/            # Başlangıç site şablonları
├── frontend/                 # React + TypeScript frontend
│   └── src/
│       ├── components/       # UI bileşenleri
│       ├── lib/              # Araçlar & i18n
│       └── App.tsx           # Ana uygulama bileşeni
├── pkg/
│   └── downloader/           # İkili dosya indirme yöneticisi
├── build/                    # Derleme varlıkları (simgeler, manifest)
└── docs/                     # Belgeler ve ekran görüntüleri
```

## 🤝 Katkıda Bulunma

Katkılarınızı bekliyoruz! Başlamak için:

1. Depoyu **fork**'layın
2. Bir **özellik dalı** oluşturun: `git checkout -b feature/harika-ozellik`
3. Değişikliklerinizi **commit**'leyin: `git commit -m 'feat: harika özellik ekle'`
4. Dalı **push**'layın: `git push origin feature/harika-ozellik`
5. Bir **Pull Request** açın

## 📄 Lisans

Bu proje **MIT Lisansı** altında lisanslanmıştır — detaylar için [LICENSE](LICENSE) dosyasına bakın.

---

<div align="center">

**NovaWP** ile 💜 yapılmıştır

⭐ Beğendiyseniz bir yıldız bırakın! ⭐

</div>
