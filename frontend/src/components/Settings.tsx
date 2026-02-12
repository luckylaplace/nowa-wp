import { useState, useEffect } from 'react';
import { motion } from 'framer-motion';
import { Moon, Sun, Monitor, ShieldCheck, Info, Github, Cpu, Database, Server } from 'lucide-react';
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { useLanguage } from "@/lib/i18n";

interface SettingsProps {
    theme: 'dark' | 'light';
    toggleTheme: () => void;
    getSetupStatus: () => Promise<any>;
}

export function Settings({ theme, toggleTheme, getSetupStatus }: SettingsProps) {
    const [setupStatus, setSetupStatus] = useState<any>(null);
    const { t } = useLanguage();

    useEffect(() => {
        getSetupStatus().then(setSetupStatus);
    }, []);

    return (
        <div className="flex-1 flex flex-col h-full bg-background/30 backdrop-blur-sm overflow-hidden">
            <div className="px-8 pt-8 pb-5">
                <h1 className="text-2xl font-bold tracking-tight text-foreground">{t('settingsTitle')}</h1>
                <p className="text-muted-foreground mt-1 text-sm">{t('settingsDesc')}</p>
            </div>

            <div className="flex-1 overflow-y-auto custom-scroll px-8 pb-8 space-y-6">
                {/* Appearance Section */}
                <motion.section
                    initial={{ opacity: 0, y: 8 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.2 }}
                    className="space-y-3"
                >
                    <div className="flex items-center gap-2 text-[13px] font-semibold text-foreground uppercase tracking-wider">
                        <Monitor className="w-4 h-4 text-primary" />
                        <h2>{t('general')}</h2>
                    </div>

                    <div className="glass-card rounded-xl p-5">
                        <div className="flex items-center justify-between">
                            <div>
                                <h3 className="font-medium text-foreground text-sm">{t('theme')}</h3>
                                <p className="text-xs text-muted-foreground mt-0.5">Uygulamanın görünümünü değiştirin.</p>
                            </div>
                            <div className="flex items-center gap-1 bg-muted/50 p-1 rounded-lg border border-border/30">
                                <button
                                    onClick={() => theme === 'dark' && toggleTheme()}
                                    className={cn(
                                        "flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-medium transition-all",
                                        theme === 'light'
                                            ? "bg-background text-foreground shadow-sm"
                                            : "text-muted-foreground hover:text-foreground"
                                    )}
                                >
                                    <Sun className="w-3.5 h-3.5" />
                                    {t('light')}
                                </button>
                                <button
                                    onClick={() => theme === 'light' && toggleTheme()}
                                    className={cn(
                                        "flex items-center gap-1.5 px-3 py-1.5 rounded-md text-xs font-medium transition-all",
                                        theme === 'dark'
                                            ? "bg-background text-foreground shadow-sm"
                                            : "text-muted-foreground hover:text-foreground"
                                    )}
                                >
                                    <Moon className="w-3.5 h-3.5" />
                                    {t('dark')}
                                </button>
                            </div>
                        </div>
                    </div>
                </motion.section>

                {/* System Status */}
                <motion.section
                    initial={{ opacity: 0, y: 8 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.2, delay: 0.05 }}
                    className="space-y-3"
                >
                    <div className="flex items-center gap-2 text-[13px] font-semibold text-foreground uppercase tracking-wider">
                        <ShieldCheck className="w-4 h-4 text-primary" />
                        <h2>{t('services')}</h2>
                    </div>

                    <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                        <StatusCard icon={<Cpu className="w-4 h-4" />} title="PHP Servisi" status={setupStatus?.phpInstalled} version="8.2.x" />
                        <StatusCard icon={<Server className="w-4 h-4" />} title="Nginx Web Sunucusu" status={setupStatus?.nginxInstalled} version="1.24.x" />
                        <StatusCard icon={<Database className="w-4 h-4" />} title="MariaDB Veritabanı" status={setupStatus?.mariadbInstalled} version="11.x" />
                        <StatusCard icon={<ShieldCheck className="w-4 h-4" />} title="Cloudflare Tunnel" status={setupStatus?.cloudflaredInstalled} version="Latest" />
                    </div>
                </motion.section>

                {/* About */}
                <motion.section
                    initial={{ opacity: 0, y: 8 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.2, delay: 0.1 }}
                    className="space-y-3"
                >
                    <div className="flex items-center gap-2 text-[13px] font-semibold text-foreground uppercase tracking-wider">
                        <Info className="w-4 h-4 text-primary" />
                        <h2>{t('about')}</h2>
                    </div>

                    <div className="glass-card rounded-xl p-6 text-center space-y-3 relative overflow-hidden">
                        <div className="absolute top-0 right-0 p-3 opacity-5">
                            <Monitor className="w-24 h-24" />
                        </div>
                        <div>
                            <h3 className="text-lg font-bold text-foreground">NovaWP</h3>
                            <p className="text-xs text-muted-foreground">Sürüm 1.0.2 (Alpha)</p>
                        </div>
                        <p className="text-sm text-muted-foreground max-w-md mx-auto">
                            Modern ve hızlı WordPress yerel geliştirme ortamı.
                        </p>
                        <div className="flex justify-center gap-3 pt-1">
                            <Button variant="outline" size="sm" className="gap-1.5 h-8 text-xs" onClick={() => (window as any).runtime.BrowserOpenURL("https://github.com")}>
                                <Github className="w-3.5 h-3.5" />
                                GitHub
                            </Button>
                        </div>
                    </div>
                </motion.section>
            </div>
        </div>
    );
}

function StatusCard({ icon, title, status, version }: { icon: any, title: string, status: boolean, version: string }) {
    return (
        <div className="glass-card rounded-xl p-4 flex items-center justify-between">
            <div className="flex items-center gap-3">
                <div className={cn(
                    "p-2 rounded-lg",
                    status ? "bg-emerald-500/10 text-emerald-500" : "bg-red-500/10 text-red-400"
                )}>
                    {icon}
                </div>
                <div>
                    <h3 className="font-medium text-foreground text-sm">{title}</h3>
                    <p className="text-[11px] text-muted-foreground">v{version}</p>
                </div>
            </div>
            <div className={cn(
                "px-2 py-0.5 rounded-full text-[10px] font-semibold",
                status
                    ? "bg-emerald-500/10 text-emerald-500"
                    : "bg-red-500/10 text-red-400"
            )}>
                {status ? "Yüklü" : "Eksik"}
            </div>
        </div>
    );
}
