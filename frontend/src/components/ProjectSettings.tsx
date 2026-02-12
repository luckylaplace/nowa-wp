import { useState, useEffect } from 'react';
import { motion } from 'framer-motion';
import { Save, RefreshCw, Settings, Check, Globe, Cpu, ShieldCheck } from 'lucide-react';
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { cn } from "@/lib/utils";

interface ProjectSettingsProps {
    projectName: string;
    onUpdate: () => void;
}

export function ProjectSettings({ projectName, onUpdate }: ProjectSettingsProps) {
    const [config, setConfig] = useState<any>(null);
    const [loading, setLoading] = useState(false);
    const [saved, setSaved] = useState(false);

    const fetchConfig = async () => {
        setLoading(true);
        try {
            // @ts-ignore
            const cfg = await window.go.main.App.GetProjectConfig(projectName);
            setConfig(cfg);
        } catch (e) { console.error(e); }
        finally { setLoading(false); }
    };

    useEffect(() => { fetchConfig(); }, [projectName]);

    const saveConfig = async () => {
        setLoading(true);
        try {
            // @ts-ignore
            await window.go.main.App.UpdateProjectConfig(projectName, config);
            setSaved(true);
            setTimeout(() => setSaved(false), 2000);
            onUpdate();
        } catch (e) { alert("Kaydetme başarısız: " + e); }
        finally { setLoading(false); }
    };

    if (!config) return (
        <div className="flex items-center justify-center py-12 text-muted-foreground gap-2 text-sm">
            <RefreshCw className="w-4 h-4 animate-spin" /> Yapılandırma yükleniyor...
        </div>
    );

    const settingsGroups = [
        {
            title: 'Alan Adı',
            icon: <Globe className="w-4 h-4 text-blue-500" />,
            iconBg: 'bg-blue-500/10',
            fields: [
                { key: 'domain', label: 'Domain', value: config.domain || '', placeholder: 'site.local' },
            ]
        },
        {
            title: 'PHP',
            icon: <Cpu className="w-4 h-4 text-purple-500" />,
            iconBg: 'bg-purple-500/10',
            fields: [
                { key: 'phpVersion', label: 'PHP Sürümü', value: config.phpVersion || '8.2', placeholder: '8.2' },
            ]
        },
        {
            title: 'SSL',
            icon: <ShieldCheck className="w-4 h-4 text-emerald-500" />,
            iconBg: 'bg-emerald-500/10',
            fields: [
                { key: 'https', label: 'HTTPS', value: config.https ? 'Evet' : 'Hayır', placeholder: 'true/false', isToggle: true },
            ]
        },
    ];

    return (
        <motion.div
            initial={{ opacity: 0, y: 8 }}
            animate={{ opacity: 1, y: 0 }}
            className="space-y-5 max-w-2xl"
        >
            <div className="flex items-center justify-between">
                <div className="flex items-center gap-2.5">
                    <div className="p-2 bg-primary/10 rounded-lg">
                        <Settings className="w-4 h-4 text-primary" />
                    </div>
                    <div>
                        <h3 className="font-semibold text-foreground text-sm">Proje Ayarları</h3>
                        <p className="text-[11px] text-muted-foreground">Bu projeye özel yapılandırmalar.</p>
                    </div>
                </div>
                <div className="flex gap-2">
                    <Button variant="ghost" size="icon" onClick={fetchConfig} className="h-8 w-8 hover:text-primary" title="Yenile">
                        <RefreshCw className={cn("w-3.5 h-3.5", loading && 'animate-spin')} />
                    </Button>
                    <Button size="sm" onClick={saveConfig} disabled={loading} className="h-8 gap-1.5 bg-primary hover:bg-primary/90 text-primary-foreground text-xs">
                        {saved ? <><Check className="w-3 h-3" /> Kaydedildi</> : <><Save className="w-3 h-3" /> Kaydet</>}
                    </Button>
                </div>
            </div>

            {settingsGroups.map((group) => (
                <div key={group.title} className="glass-card rounded-xl p-5">
                    <div className="flex items-center gap-2.5 mb-4">
                        <div className={cn("p-1.5 rounded-lg", group.iconBg)}>
                            {group.icon}
                        </div>
                        <h4 className="font-medium text-sm text-foreground">{group.title}</h4>
                    </div>
                    <div className="space-y-3">
                        {group.fields.map((field) => (
                            <div key={field.key} className="space-y-1.5">
                                <Label className="text-[11px] text-muted-foreground font-semibold uppercase tracking-wider">{field.label}</Label>
                                {(field as any).isToggle ? (
                                    <button
                                        onClick={() => setConfig({ ...config, https: !config.https })}
                                        className={cn(
                                            "w-11 h-6 rounded-full relative transition-colors duration-200",
                                            config.https ? "bg-emerald-500" : "bg-muted"
                                        )}
                                    >
                                        <div className={cn(
                                            "w-5 h-5 bg-white rounded-full absolute top-0.5 transition-all duration-200 shadow-sm",
                                            config.https ? "left-[22px]" : "left-0.5"
                                        )} />
                                    </button>
                                ) : (
                                    <Input
                                        value={field.value}
                                        onChange={(e) => setConfig({ ...config, [field.key]: e.target.value })}
                                        placeholder={field.placeholder}
                                        className="bg-muted/30 border-border/50 text-foreground text-sm h-9"
                                    />
                                )}
                            </div>
                        ))}
                    </div>
                </div>
            ))}
        </motion.div>
    );
}
