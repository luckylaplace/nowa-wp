import React, { createContext, useContext, useState, useEffect, ReactNode } from 'react';

type Language = 'tr' | 'en';

const translations = {
    tr: {
        // Sidebar
        sites: "Siteler",
        templates: "Şablonlar",
        plugins: "Eklentiler",
        settings: "Ayarlar",

        // SiteList
        mySites: "Sitelerim",
        projectCount: "{{count}} proje",
        activeCount: "{{count}} aktif",
        newSite: "Yeni Site",
        newProject: "Yeni Proje",
        running: "Çalışıyor",
        stopped: "Durduruldu",
        manage: "Yönet",
        deleteConfirm: "\"{{name}}\" sitesini silmek istediğinize emin misiniz?",

        // SiteDetails
        back: "Geri",
        openSite: "Siteyi Aç",
        adminPanel: "Admin Panel",
        folder: "Klasör",
        database: "Veritabanı",
        phpVersion: "PHP Sürümü",
        webServer: "Web Sunucusu",
        start: "Başlat",
        stop: "Durdur",
        delete: "Sil",
        liveLink: "Live Link",
        liveLinkDesc: "Sitenizi geçici olarak internete açın.",
        startShare: "Paylaşımı Başlat",
        sharing: "Paylaşılıyor...",
        stopShare: "Paylaşımı Durdur",
        openUrl: "Adrese Git",
        overview: "Genel Bakış",
        tools: "Araçlar",
        ssl: "SSL",
        mail: "Mail",
        viewSite: "Siteyi Görüntüle",
        wpAdmin: "WP Admin",
        serverEnv: "Sunucu Ortamı",
        diskUsage: "Disk Kullanımı",
        paths: "Site Yolları",
        projectPath: "Proje Klasörü",
        logs: "Log Dosyaları",
        view: "Görüntüle",
        openInFolder: "Klasörde Aç",
        dbConnection: "Veritabanı Bağlantısı",
        dbAccess: "Erişim bilgileri ve yönetim",
        dbName: "Veritabanı Adı",
        dbUser: "Kullanıcı",
        password: "Şifre",
        quickActions: "Hızlı İşlemler",
        clearCache: "Önbellek Temizle",
        updatePlugins: "Eklentileri Güncelle",
        sslActive: "SSL Sertifikası Aktif",
        sslDesc: "Güvenli bağlantı (HTTPS) etkinleştirildi.",
        mailCatcher: "Mail Catcher",
        mailDesc: "Yerel e-posta testi",
        openInBrowser: "Tarayıcıda Aç",
        copy: "Kopyala",
        copied: "Kopyalandı",
        qrTitle: "Live Link QR Kodu",
        qrDesc: "Bu kodu mobil cihazınızla taratarak sitenize erişebilirsiniz.",

        // Templates
        templatesTitle: "Şablonlar",
        templatesDesc: "Hazır yapılandırmalarla hızlı başlayın.",
        comingSoon: "Yakında",
        comingSoonDesc: "Bu özellik geliştirme aşamasında.",

        // Settings
        settingsTitle: "Ayarlar",
        settingsDesc: "Uygulama ve servis yapılandırmaları.",
        general: "Genel",
        services: "Servisler",
        about: "Hakkında",
        language: "Dil",
        theme: "Tema",
        dark: "Karanlık",
        light: "Aydınlık",

        // Wizard
        setupTitle: "NovaWP Kurulumu",
        setupDesc: "Yerel geliştirme ortamınız hazırlanıyor.",
        startSetup: "Kurulumu Başlat",
        initializing: "Başlatılıyor...",

        // Project Wizard
        createProjectTitle: "Yeni Proje Oluştur",
        projectName: "Proje Adı",
        projectType: "Proje Tipi",
        wordpress: "WordPress",
        emptyPhp: "Boş PHP",
        adminUser: "Yönetici Adı",
        adminPass: "Yönetici Şifresi",
        create: "Oluştur",
        cancel: "İptal",
        domain: "Alan Adı",
        phpVer: "PHP Sürümü",

        // Delete Dialog
        deleteTitle: "Siteyi Sil",
        deleteDesc: "\"{{name}}\" sitesi ve tüm verileri kalıcı olarak silinecek. Bu işlem geri alınamaz.",
        deleteButton: "Evet, Siteyi Sil",
        deleteCancel: "Vazgeç",

        // Misc
        lightMode: "Aydınlık Mod",
        darkMode: "Karanlık Mod",
        liveLinkError: "Live Link başlatılamadı.",
        error: "Hata",
    },
    en: {
        // Sidebar
        sites: "Sites",
        templates: "Templates",
        plugins: "Plugins",
        settings: "Settings",

        // SiteList
        mySites: "My Sites",
        projectCount: "{{count}} projects",
        activeCount: "{{count}} active",
        newSite: "New Site",
        newProject: "New Project",
        running: "Running",
        stopped: "Stopped",
        manage: "Manage",
        deleteConfirm: "Are you sure you want to delete \"{{name}}\"?",

        // SiteDetails
        back: "Back",
        openSite: "Open Site",
        adminPanel: "Admin Panel",
        folder: "Folder",
        database: "Database",
        phpVersion: "PHP Version",
        webServer: "Web Server",
        start: "Start",
        stop: "Stop",
        delete: "Delete",
        liveLink: "Live Link",
        liveLinkDesc: "Expose your local site to the internet.",
        startShare: "Start Sharing",
        sharing: "Sharing...",
        stopShare: "Stop Sharing",
        openUrl: "Open URL",
        overview: "Overview",
        tools: "Tools",
        ssl: "SSL",
        mail: "Mail",
        viewSite: "View Site",
        wpAdmin: "WP Admin",
        serverEnv: "Server Environment",
        diskUsage: "Disk Usage",
        paths: "Site Paths",
        projectPath: "Project Folder",
        logs: "Log Files",
        view: "View",
        openInFolder: "Open in Folder",
        dbConnection: "Database Connection",
        dbAccess: "Access details and management",
        dbName: "Database Name",
        dbUser: "User",
        password: "Password",
        quickActions: "Quick Actions",
        clearCache: "Clear Cache",
        updatePlugins: "Update Plugins",
        sslActive: "SSL Certificate Active",
        sslDesc: "Secure connection (HTTPS) enabled.",
        mailCatcher: "Mail Catcher",
        mailDesc: "Local email testing",
        openInBrowser: "Open in Browser",
        copy: "Copy",
        copied: "Copied",
        qrTitle: "Live Link QR Code",
        qrDesc: "Scan this code with your mobile device to access your site.",

        // Templates
        templatesTitle: "Templates",
        templatesDesc: "Start fast with ready configurations.",
        comingSoon: "Coming Soon",
        comingSoonDesc: "This feature is under development.",

        // Settings
        settingsTitle: "Settings",
        settingsDesc: "Application and service configurations.",
        general: "General",
        services: "Services",
        about: "About",
        language: "Language",
        theme: "Theme",
        dark: "Dark",
        light: "Light",

        // Wizard
        setupTitle: "NovaWP Setup",
        setupDesc: "Preparing your local development environment.",
        startSetup: "Start Setup",
        initializing: "Initializing...",

        // Project Wizard
        createProjectTitle: "Create New Project",
        projectName: "Project Name",
        projectType: "Project Type",
        wordpress: "WordPress",
        emptyPhp: "Empty PHP",
        adminUser: "Admin Username",
        adminPass: "Admin Password",
        create: "Create",
        cancel: "Cancel",
        domain: "Domain",
        phpVer: "PHP Version",

        // Delete Dialog
        deleteTitle: "Delete Site",
        deleteDesc: "\"{{name}}\" and all its data will be permanently deleted. This action cannot be undone.",
        deleteButton: "Yes, Delete Site",
        deleteCancel: "Cancel",

        // Misc
        lightMode: "Light Mode",
        darkMode: "Dark Mode",
        liveLinkError: "Failed to start Live Link.",
        error: "Error",
    }
};

type Params = Record<string, string | number>;

interface LanguageContextType {
    lang: Language;
    setLang: (lang: Language) => void;
    t: (key: keyof typeof translations['tr'], params?: Params) => string;
}

const LanguageContext = createContext<LanguageContextType | undefined>(undefined);

export const LanguageProvider = ({ children }: { children: ReactNode }) => {
    const [lang, setLangState] = useState<Language>(() => {
        const saved = localStorage.getItem('novawp_lang');
        return (saved as Language) || 'tr';
    });

    useEffect(() => {
        localStorage.setItem('novawp_lang', lang);
    }, [lang]);

    const setLang = (l: Language) => setLangState(l);

    const t = (key: keyof typeof translations['tr'], params?: Params) => {
        const dict = translations[lang] || translations['tr'];
        let text = (dict as any)[key] || key;

        if (params) {
            Object.entries(params).forEach(([k, v]) => {
                text = text.replace(`{{${k}}}`, String(v));
            });
        }

        return text;
    };

    return (
        <LanguageContext.Provider value={{ lang, setLang, t }}>
            {children}
        </LanguageContext.Provider>
    );
};

export const useLanguage = () => {
    const context = useContext(LanguageContext);
    if (!context) {
        throw new Error('useLanguage must be used within a LanguageProvider');
    }
    return context;
};
