import { useState, useEffect } from 'react';
import { motion } from 'framer-motion';
import { Save, RefreshCw, Cpu, Check } from 'lucide-react';
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

export function PhpConfigEditor() {
    const [config, setConfig] = useState<Record<string, string>>({});
    const [loading, setLoading] = useState(false);
    const [saved, setSaved] = useState(false);

    const fetchConfig = async () => {
        setLoading(true);
        try {
            // @ts-ignore
            const cfg = await window.go.main.App.GetPhpConfig();
            setConfig(cfg || {});
        } catch (e) { console.error(e); }
        finally { setLoading(false); }
    };

    useEffect(() => { fetchConfig(); }, []);

    const saveConfig = async () => {
        setLoading(true);
        try {
            // @ts-ignore
            await window.go.main.App.UpdatePhpConfig(config);
            setSaved(true);
            setTimeout(() => setSaved(false), 2000);
        } catch (e) { alert("Kaydetme başarısız: " + e); }
        finally { setLoading(false); }
    };

    const fields = [
        { key: 'memory_limit', label: 'Bellek Limiti', placeholder: '256M' },
        { key: 'upload_max_filesize', label: 'Maks. Dosya Boyutu', placeholder: '64M' },
        { key: 'post_max_size', label: 'Maks. POST Boyutu', placeholder: '64M' },
        { key: 'max_execution_time', label: 'Maks. Çalışma Süresi', placeholder: '300' },
    ];

    return (
        <motion.div
            initial={{ opacity: 0, y: 8 }}
            animate={{ opacity: 1, y: 0 }}
            className="glass-card rounded-2xl p-5"
        >
            <div className="flex justify-between items-center mb-5">
                <div className="flex items-center gap-2.5">
                    <div className="p-2 bg-purple-500/10 rounded-lg">
                        <Cpu className="w-4 h-4 text-purple-500" />
                    </div>
                    <div>
                        <h3 className="font-semibold text-foreground text-sm">PHP Yapılandırması</h3>
                        <p className="text-[11px] text-muted-foreground">Global PHP ayarlarını düzenleyin.</p>
                    </div>
                </div>
                <div className="flex gap-2">
                    <Button variant="ghost" size="icon" onClick={fetchConfig} className="h-8 w-8 hover:text-primary" title="Yenile">
                        <RefreshCw className={`w-3.5 h-3.5 ${loading ? 'animate-spin' : ''}`} />
                    </Button>
                    <Button size="sm" onClick={saveConfig} disabled={loading} className="h-8 gap-1.5 bg-primary hover:bg-primary/90 text-primary-foreground text-xs">
                        {saved ? <><Check className="w-3 h-3" /> Kaydedildi</> : <><Save className="w-3 h-3" /> Kaydet</>}
                    </Button>
                </div>
            </div>

            <div className="grid grid-cols-2 gap-4">
                {fields.map(({ key, label, placeholder }) => (
                    <div key={key} className="space-y-1.5">
                        <Label className="text-[11px] text-muted-foreground font-semibold uppercase tracking-wider">{label}</Label>
                        <Input
                            value={config[key] || ''}
                            onChange={(e) => setConfig({ ...config, [key]: e.target.value })}
                            placeholder={placeholder}
                            className="bg-muted/30 border-border/50 text-foreground font-mono text-sm h-9"
                        />
                    </div>
                ))}
            </div>
        </motion.div>
    );
}
