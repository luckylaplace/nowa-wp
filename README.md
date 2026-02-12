<div align="center">

<img src="frontend/src/assets/app-icon.png" alt="NovaWP" width="140" height="140">

# NovaWP

<h3>⚡ The Modern Local WordPress Development Environment</h3>

<p>
  <strong>Free</strong> · <strong>Open Source</strong> · <strong>Blazing Fast</strong> · <strong>No Docker Required</strong>
</p>

<br>

[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev)
[![Wails](https://img.shields.io/badge/Wails-v2-DF3333?style=for-the-badge&logo=webassembly&logoColor=white)](https://wails.io)
[![React](https://img.shields.io/badge/React-18-61DAFB?style=for-the-badge&logo=react&logoColor=black)](https://react.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-5-3178C6?style=for-the-badge&logo=typescript&logoColor=white)](https://typescriptlang.org)
[![License](https://img.shields.io/badge/License-MIT-A855F7?style=for-the-badge)](LICENSE)
[![Platform](https://img.shields.io/badge/Windows-0078D6?style=for-the-badge&logo=windows&logoColor=white)](#)

<br>

<img src="docs/images/en/sites_dark.png" alt="NovaWP Preview" width="100%">

<br>

</div>

---

> **🇬🇧 English** &nbsp;|&nbsp; [🇹🇷 Türkçe](#-türkçe-1)

---

<!-- ==================== ENGLISH ==================== -->

<details open>
<summary><h2>🇬🇧 English</h2></summary>

### 💡 What is NovaWP?

**NovaWP** is a native desktop application for Windows that lets you create and manage local WordPress development sites — **in seconds, with zero complexity.**

> Think of it as a **free, open-source alternative to LocalWP** — but built with Go + React for native performance, without Docker overhead.

---

### ✨ Key Features

<table>
<tr>
<td width="50%">

🚀 **One-Click WordPress Setup**
<br><sub>Create fully installed WordPress sites in seconds — database, config, and all.</sub>

🌐 **Custom `.local` Domains**
<br><sub>Each site gets its own domain (e.g. `mysite.local`). No port numbers to remember.</sub>

🔒 **Auto SSL/HTTPS**
<br><sub>Self-signed certificates with custom Root CA. HTTPS just works.</sub>

🗂️ **Multi-Site Management**
<br><sub>Run and manage multiple projects simultaneously with independent services.</sub>

📋 **Built-in WP-CLI**
<br><sub>Run WP-CLI commands directly from the app — no terminal needed.</sub>

🐛 **Xdebug Toggle**
<br><sub>Enable/disable Xdebug with a single click. No config editing.</sub>

</td>
<td width="50%">

🔗 **Live Link (Public Sharing)**
<br><sub>Share your local site with clients via Cloudflare Tunnel — no port forwarding.</sub>

📧 **MailHog (Email Catching)**
<br><sub>All outgoing emails are captured locally. Never send test emails to real users.</sub>

🗄️ **Adminer (Database UI)**
<br><sub>Visual database management built right into every site.</sub>

⚙️ **PHP Configuration**
<br><sub>Adjust memory_limit, upload_max_filesize, post_max_size from the UI.</sub>

🌗 **Dark & Light Mode**
<br><sub>Beautiful interface with theme switching.</sub>

🌍 **Multi-Language (EN/TR)**
<br><sub>Full English and Turkish interface support.</sub>

</td>
</tr>
</table>

---

### 📸 Screenshots

<details>
<summary>🖥️ <strong>Dashboard — Dark & Light Mode</strong></summary>
<br>

| Dark Mode | Light Mode |
|:-:|:-:|
| <img src="docs/images/en/sites_dark.png" alt="Dark Mode" width="100%"> | <img src="docs/images/en/sites_light.png" alt="Light Mode" width="100%"> |

</details>

<details>
<summary>🔧 <strong>Settings & Services</strong></summary>
<br>

<div align="center">
<img src="docs/images/en/settings.png" alt="Settings" width="80%">
</div>

</details>

<details open>
<summary>🧙‍♂️ <strong>Create New Site — 4-Step Wizard</strong></summary>
<br>

Creating a WordPress site takes just **4 simple steps**:

<table>
<tr>
<td align="center" width="50%">

**Step 1 — Choose Project Type**
<br>
<img src="docs/images/en/new_site_1.png" alt="Step 1: Project Type" width="100%">
<br>
<sub>Select WordPress or Blank PHP project</sub>

</td>
<td align="center" width="50%">

**Step 2 — Name Your Site**
<br>
<img src="docs/images/en/new_site_2.png" alt="Step 2: Project Name" width="100%">
<br>
<sub>Enter a name → domain is auto-generated (<code>example.local</code>)</sub>

</td>
</tr>
<tr>
<td align="center" width="50%">

**Step 3 — WordPress Credentials**
<br>
<img src="docs/images/en/new_site_3.png" alt="Step 3: WP Credentials" width="100%">
<br>
<sub>Set admin username, password, and email</sub>

</td>
<td align="center" width="50%">

**Step 4 — Review & Create**
<br>
<img src="docs/images/en/new_site_4.png" alt="Step 4: Review" width="100%">
<br>
<sub>Review settings and hit Create — your site is ready! 🎉</sub>

</td>
</tr>
</table>

</details>

---

### 🛠️ Tech Stack

| Layer | Technology |
|-------|-----------|
| **Backend** | Go 1.24 |
| **Frontend** | React 18 · TypeScript 5 · Vite |
| **Desktop** | Wails v2 (native WebView2) |
| **Web Server** | Nginx |
| **Database** | MariaDB 10.6 |
| **PHP** | PHP 8.2 (FastCGI) |
| **Tunnel** | Cloudflare Tunnel (`cloudflared`) |
| **Mail** | MailHog |
| **SSL** | Custom Root CA + per-site certificates |

---

### 🚀 Getting Started

#### Prerequisites

| Requirement | Version | Link |
|------------|---------|------|
| Windows | 10/11 (64-bit) | — |
| Go | 1.24+ | [Download](https://go.dev/dl/) |
| Node.js | 18+ | [Download](https://nodejs.org/) |
| Wails CLI | Latest | `go install github.com/wailsapp/wails/v2/cmd/wails@latest` |

#### Installation

```bash
# Clone the repository
git clone https://github.com/luckylaplace/nowa-wp.git
cd nowa-wp

# Install frontend dependencies
cd frontend && npm install && cd ..

# Run in development mode
wails dev

# Build for production
wails build
```

#### First Launch

1. 🧙 **Setup Wizard** automatically downloads all binaries (PHP, Nginx, MariaDB, Cloudflared, MailHog)
2. ➕ Click **"New Site"** to open the creation wizard
3. 🚀 Click **Start** — your site is live at `http://yoursite.local`

---

### 📁 Project Structure

```
nova_wp/
├── app.go                    # Wails application bindings
├── main.go                   # Entry point
├── internal/
│   ├── config/               # Project config management
│   ├── database/             # MariaDB lifecycle
│   ├── hosts/                # Windows hosts file (elevated)
│   ├── logs/                 # Real-time log streaming
│   ├── platform/             # OS-specific utilities
│   ├── ports/                # Port allocation & conflict detection
│   ├── project/              # Project CRUD & lifecycle
│   ├── service/              # Nginx, PHP, Cloudflared orchestration
│   ├── ssl/                  # Certificate generation
│   └── templates/            # Starter site templates
├── frontend/src/
│   ├── components/           # React UI components
│   ├── lib/                  # i18n, utilities
│   └── App.tsx               # Main app
├── pkg/downloader/           # Binary download manager
├── build/                    # Icons, manifests, installer
└── docs/                     # Screenshots & documentation
```

---

### 🤝 Contributing

1. **Fork** the repo
2. **Create** a branch: `git checkout -b feature/awesome`
3. **Commit**: `git commit -m 'feat: add awesome feature'`
4. **Push**: `git push origin feature/awesome`
5. Open a **Pull Request**

---

### 📄 License

MIT License — see [LICENSE](LICENSE) for details.

</details>

---

<!-- ==================== TÜRKÇE ==================== -->

<details>
<summary><h2>🇹🇷 Türkçe</h2></summary>

### 💡 NovaWP Nedir?

**NovaWP**, Windows için yerleşik bir masaüstü uygulamasıdır. Yerel WordPress geliştirme sitelerini **saniyeler içinde, sıfır karmaşıklıkla** oluşturup yönetmenizi sağlar.

> **LocalWP'nin ücretsiz, açık kaynak alternatifi** olarak düşünebilirsiniz — Docker gerektirmeden, Go + React ile native performans sunar.

---

### ✨ Temel Özellikler

<table>
<tr>
<td width="50%">

🚀 **Tek Tıkla WordPress Kurulumu**
<br><sub>Saniyeler içinde WordPress siteleri oluşturun — veritabanı, yapılandırma, her şey hazır.</sub>

🌐 **Özel `.local` Alan Adları**
<br><sub>Her site kendi alan adını alır (ör. `sitead.local`). Port numarası hatırlamaya gerek yok.</sub>

🔒 **Otomatik SSL/HTTPS**
<br><sub>Özel Root CA ile kendinden imzalı sertifikalar. HTTPS hemen çalışır.</sub>

🗂️ **Çoklu Site Yönetimi**
<br><sub>Birden fazla projeyi bağımsız servislerle eş zamanlı çalıştırın.</sub>

📋 **Dahili WP-CLI**
<br><sub>WP-CLI komutlarını doğrudan uygulamadan çalıştırın.</sub>

🐛 **Xdebug Aç/Kapa**
<br><sub>Tek tıkla Xdebug'ı etkinleştirin/devre dışı bırakın.</sub>

</td>
<td width="50%">

🔗 **Canlı Link (Herkese Açık Paylaşım)**
<br><sub>Cloudflare Tunnel ile yerel sitenizi müşterilerle paylaşın — port yönlendirme gereksiz.</sub>

📧 **MailHog (E-posta Yakalama)**
<br><sub>Giden tüm e-postalar yerel olarak yakalanır. Test e-postaları gerçek kullanıcılara ulaşmaz.</sub>

🗄️ **Adminer (Veritabanı Arayüzü)**
<br><sub>Her siteye entegre görsel veritabanı yönetimi.</sub>

⚙️ **PHP Yapılandırması**
<br><sub>memory_limit, upload_max_filesize, post_max_size gibi ayarları arayüzden değiştirin.</sub>

🌗 **Karanlık & Aydınlık Mod**
<br><sub>Tema değiştirme destekli güzel arayüz.</sub>

🌍 **Çoklu Dil (EN/TR)**
<br><sub>Tam İngilizce ve Türkçe arayüz desteği.</sub>

</td>
</tr>
</table>

---

### 📸 Ekran Görüntüleri

<details>
<summary>🖥️ <strong>Ana Sayfa — Karanlık & Aydınlık Mod</strong></summary>
<br>

| Karanlık Mod | Aydınlık Mod |
|:-:|:-:|
| <img src="docs/images/tr/Siteler_dark.png" alt="Karanlık Mod" width="100%"> | <img src="docs/images/tr/Siteler_light.png" alt="Aydınlık Mod" width="100%"> |

</details>

<details>
<summary>📊 <strong>Site Detayı & Sunucu Bilgileri</strong></summary>
<br>

<div align="center">
<img src="docs/images/tr/site_detail.png" alt="Site Detayı" width="80%">
</div>

<sub>Sunucu ortamı, disk kullanımı, site yolları — her şey tek bakışta.</sub>

</details>

<details>
<summary>🔧 <strong>Ayarlar & Servisler</strong></summary>
<br>

<div align="center">
<img src="docs/images/tr/settings.png" alt="Ayarlar" width="80%">
</div>

</details>

<details open>
<summary>🧙‍♂️ <strong>Yeni Site Oluşturma — 4 Adımlı Sihirbaz</strong></summary>
<br>

WordPress sitesi oluşturmak sadece **4 kolay adım**:

<table>
<tr>
<td align="center" width="50%">

**1. Adım — Proje Tipini Seçin**
<br>
<img src="docs/images/tr/new_site_1.png" alt="Adım 1: Proje Tipi" width="100%">
<br>
<sub>WordPress veya Boş PHP projesi seçin</sub>

</td>
<td align="center" width="50%">

**2. Adım — Sitenize İsim Verin**
<br>
<img src="docs/images/tr/new_site_2.png" alt="Adım 2: Proje Adı" width="100%">
<br>
<sub>İsim girin → alan adı otomatik oluşturulur (<code>ornek.local</code>)</sub>

</td>
</tr>
<tr>
<td align="center" width="50%">

**3. Adım — WordPress Hesap Bilgileri**
<br>
<img src="docs/images/tr/new_site_3.png" alt="Adım 3: WP Bilgileri" width="100%">
<br>
<sub>Admin kullanıcı adı, şifre ve e-posta belirleyin</sub>

</td>
<td align="center" width="50%">

**4. Adım — Kontrol Et ve Oluştur**
<br>
<img src="docs/images/tr/new_site_4.png" alt="Adım 4: Kontrol" width="100%">
<br>
<sub>Ayarları gözden geçirin ve Oluştur'a basın — siteniz hazır! 🎉</sub>

</td>
</tr>
</table>

</details>

---

### 🛠️ Teknoloji Yığını

| Katman | Teknoloji |
|--------|-----------|
| **Backend** | Go 1.24 |
| **Frontend** | React 18 · TypeScript 5 · Vite |
| **Masaüstü** | Wails v2 (native WebView2) |
| **Web Sunucu** | Nginx |
| **Veritabanı** | MariaDB 10.6 |
| **PHP** | PHP 8.2 (FastCGI) |
| **Tünel** | Cloudflare Tunnel (`cloudflared`) |
| **Mail** | MailHog |
| **SSL** | Özel Root CA + site bazlı sertifikalar |

---

### 🚀 Hızlı Başlangıç

#### Gereksinimler

| Gereksinim | Sürüm | Link |
|-----------|-------|------|
| Windows | 10/11 (64-bit) | — |
| Go | 1.24+ | [İndir](https://go.dev/dl/) |
| Node.js | 18+ | [İndir](https://nodejs.org/) |
| Wails CLI | Son sürüm | `go install github.com/wailsapp/wails/v2/cmd/wails@latest` |

#### Kurulum

```bash
# Depoyu klonlayın
git clone https://github.com/luckylaplace/nowa-wp.git
cd nowa-wp

# Frontend bağımlılıklarını yükleyin
cd frontend && npm install && cd ..

# Geliştirme modunda çalıştırın
wails dev

# Üretim için derleyin
wails build
```

#### İlk Çalıştırma

1. 🧙 **Kurulum Sihirbazı** tüm bileşenleri otomatik indirir (PHP, Nginx, MariaDB, Cloudflared, MailHog)
2. ➕ **"Yeni Site"** butonuna basarak oluşturma sihirbazını açın
3. 🚀 **Başlat**'a tıklayın — siteniz `http://siteniz.local` adresinde yayında

---

### 📁 Proje Yapısı

```
nova_wp/
├── app.go                    # Wails uygulama bağlantıları
├── main.go                   # Giriş noktası
├── internal/
│   ├── config/               # Proje yapılandırma yönetimi
│   ├── database/             # MariaDB yaşam döngüsü
│   ├── hosts/                # Windows hosts dosyası (yükseltilmiş yetki)
│   ├── logs/                 # Gerçek zamanlı log akışı
│   ├── platform/             # İşletim sistemi yardımcıları
│   ├── ports/                # Port tahsisi ve çakışma tespiti
│   ├── project/              # Proje CRUD ve yaşam döngüsü
│   ├── service/              # Nginx, PHP, Cloudflared orkestrasyonu
│   ├── ssl/                  # Sertifika üretimi
│   └── templates/            # Başlangıç site şablonları
├── frontend/src/
│   ├── components/           # React UI bileşenleri
│   ├── lib/                  # i18n, araçlar
│   └── App.tsx               # Ana uygulama
├── pkg/downloader/           # İkili dosya indirme yöneticisi
├── build/                    # Simgeler, manifest, yükleyici
└── docs/                     # Ekran görüntüleri ve belgeler
```

---

### 🤝 Katkıda Bulunma

1. Depoyu **fork**'layın
2. Bir **dal** oluşturun: `git checkout -b feature/harika-ozellik`
3. **Commit**'leyin: `git commit -m 'feat: harika özellik ekle'`
4. **Push**'layın: `git push origin feature/harika-ozellik`
5. Bir **Pull Request** açın

---

### 📄 Lisans

MIT Lisansı — detaylar için [LICENSE](LICENSE) dosyasına bakın.

</details>

---

<div align="center">

<br>

**NovaWP** ile 💜 geliştirilmiştir

**⭐ Beğendiyseniz bir yıldız bırakın! ⭐**

<br>

<sub>Made with ❤️ by <a href="https://github.com/luckylaplace">luckylaplace</a></sub>

</div>
