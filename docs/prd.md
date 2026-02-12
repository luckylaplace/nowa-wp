# PRD – NovaWP

## 1. Overview
NovaWP, WordPress ve PHP tabanlı projeler için **hafif, hızlı ve şeffaf** bir local development ortam yöneticisidir.
NovaWP gibi araçların aksine NovaWP, **minimum sihir**, **maksimum kontrol** prensibiyle çalışır.

## 2. Problem Tanımı
Mevcut local dev araçları:
- Aşırı ağır (Electron, gizli Docker)
- Neler çalıştığını gizliyor
- Özelleştirme zor
- Geliştirici kontrolü düşük

Kullanıcılar:
- Docker öğrenmeden local ortam istiyor
- PHP sürümünü kolay değiştirmek istiyor
- Projelerin nasıl çalıştığını açıkça görmek istiyor
- Mobil cihazlardan yerel sitelerini test etmek istiyor

## 3. Hedef Kitle
- Freelancer WordPress geliştiricileri
- Küçük–orta ölçekli ajanslar
- Junior–Mid backend/frontend geliştiriciler
- “Hızlı kur, hemen çalış” isteyenler

## 4. Ürün Hedefleri
- Tek tıkla WordPress / PHP proje oluşturma
- Hafif ve hızlı çalışma
- Docker zorunluluğu olmadan local ortam
- **Live Link (Cloudflare Tunnel)** ile anlık mobil test imkanı
- **Otomatik Kurulum Sihirbazı** ile binary bağımlılıklarını yönetme

## 5. Scope

### 5.1 MVP Scope (Olmazsa Olmaz)

#### Kurulum ve Başlangıç (Setup Wizard)
- İlk açılışta gerekli binary'lerin (PHP, Nginx, MariaDB, WP-CLI, Cloudflared, MailHog) otomatik kontrolü ve indirilmesi.
- İlerleme çubuğu ve durum bildirimi.

#### Proje Yönetimi
- Yeni proje oluşturma
  - WordPress (Otomatik `wp-config.php` ayarı, veritabanı oluşturma)
  - Boş PHP projesi
- Proje silme (Dosyalar ve veritabanı temizliği)
- Proje listeleme ve durum takibi (Running/Stopped)

#### Servis Yönetimi
- **PHP-FPM**: Çoklu sürüm desteği (örn. 8.2), dinamik port atama.
- **Nginx**: Proje bazlı site konfigürasyonu, paylaşımlı port stratejisi (80/8080).
- **MariaDB**: Gömülü veritabanı sunucusu, otomatik kullanıcı/DB oluşturma.
- **MailHog**: Yerel e-posta yakalama ve görüntüleme (Port 8025).
- Start / Stop / Restart fonksiyonları.

#### Live Link (Canlı Paylaşım)
- **Cloudflare Tunnel** entegrasyonu.
- Tek tıkla yerel siteyi internete açma (`.trycloudflare.com`).
- **QR Kod** ile mobilden hızlı erişim.
- **Akıllı URL Değiştirme**: `mu-plugin` ile WordPress asset linklerini (CSS, JS, IMG) dinamik olarak tünel adresine çevirme.

#### Konfigürasyon
- Otomatik Port Yönetimi: Port çakışmalarını önleme.
- `.local` domain desteği (Hosts dosyası yönetimi).
- PHP Ayarları Düzenleyici (`memory_limit`, `upload_max_filesize` vb.).

#### Log & Debug
- Dahili Log Görüntüleyici (Nginx, PHP, MariaDB, MailHog).
- Anlık log akışı (Log Streaming).

#### Arayüzler
- **Desktop GUI**: Wails (Go) + React + Tailwind CSS + Shadcn UI + Framer Motion.
- Modern, karanlık mod destekli, animasyonlu arayüz.

---

### 5.2 Out of Scope (MVP’de YOK)
- Plugin / Theme marketplace
- Cloud sync
- Deployment (Canlı sunucuya gönderme)
- AI entegrasyonları
- Kubernetes / prod orchestration

## 6. Kullanıcı Akışları

### Akış 1: Yeni WordPress Projesi
1. Kullanıcı "Yeni Proje" butonuna tıklar.
2. Proje adı, türü (WordPress), PHP sürümü, yönetici bilgileri girilir.
3. NovaWP:
   - Veritabanını oluşturur.
   - WordPress dosyalarını ve config'ini hazırlar.
   - Nginx ve PHP servislerini yapılandırır.
   - Hosts dosyasına ekleme yapar.
4. Site otomatik başlatılır ve tarayıcıda açılır.

### Akış 2: Live Link ile Mobil Test
1. Kullanıcı çalışan bir projenin detaylarına girer.
2. "Paylaşımı Başlat" butonuna tıklar.
3. NovaWP arka planda `cloudflared` tünelini başlatır.
4. Ekranda public bir URL ve **QR Kod** belirir.
5. Kullanıcı telefon kamerasıyla QR kodu taratır.
6. Site mobilde açılır (Resimler ve stiller `mu-plugin` sayesinde düzgün yüklenir).

## 7. Teknik Mimari

### 7.1 Genel Mimari
- **Backend Core**: Go 1.24 (Wails Framework)
- **Frontend**: React, TypeScript, Tailwind CSS, Shadcn UI
- **Veritabanı**: Gömülü MariaDB (Binary)
- **Web Sunucusu**: Nginx (Binary)

### 7.2 Klasör Yapısı (Mevcut)
nova_wp/
├─ build/             # Wails build dosyaları
├─ frontend/          # React uygulaması
│  ├─ src/
│  │  ├─ components/# UI bileşenleri (SiteDetails, LogViewer vb.)
│  │  └─ lib/       # Yardımcı fonksiyonlar
├─ internal/          # Go Backend mantığı
│  ├─ config/       # Konfigürasyon yapıları
│  ├─ database/     # MariaDB yönetim mantığı
│  ├─ hosts/        # Hosts dosyası işlemleri
│  ├─ logs/         # Log okuma ve stream işlemleri
│  ├─ platform/     # OS spesifik işlemler (Windows registry vb.)
│  ├─ ports/        # Port yönetimi
│  ├─ project/      # Proje CRUD işlemleri
│  └─ service/      # Servis yöneticisi (Nginx, PHP, Cloudflared, MailHog)
├─ pkg/
│  └─ downloader/   # Binary indirme yöneticisi
├─ app.go             # Ana uygulama API'ları
└─ main.go            # Giriş noktası

## 8. Güvenlik ve İzinler
- **Admin Yetkisi**: Hosts dosyası düzenleme ve Nginx port bağlama (80) işlemleri için uygulama "Yönetici Olarak" çalıştırılmalıdır (Manifest ile zorlanmıştır).
- **İzolasyon**: Her projenin kendi `nginx.conf` ve `php-fpm.conf` dosyaları ayrıdır.

## 9. Başarı Kriterleri (Güncel)
- [x] Kurulum sihirbazının eksiksiz çalışması.
- [x] WordPress kurulumunun ve admin girişinin sorunsuz olması.
- [x] Live Link özelliğinin mobilde assets (CSS/IMG) sorunu olmadan çalışması.
- [x] Servislerin (DB, Web, PHP) stabil başlatılıp durdurulabilmesi.
