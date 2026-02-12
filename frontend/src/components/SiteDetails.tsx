import { useState, useEffect } from 'react';
import {
    Globe,
    LayoutDashboard,
    Square,
    Play,
    Trash2,
    Copy,
    FileText,
    X,
    QrCode,
    Database,
    Wrench,
    Server,
    Folder,
    ExternalLink,
    RefreshCw,
    ShieldCheck,
    Eye,
    EyeOff,
    Mail,
    ArrowLeft,
    Check
} from 'lucide-react';
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { cn } from "@/lib/utils";
import QRCode from "react-qr-code";
import { motion } from 'framer-motion';
import { useLanguage } from "@/lib/i18n";

interface Project {
    name: string;
    type: string;
    domain: string;
    phpVersion: string;
    status: string;
    nginxPort: number;
}

interface SiteDetailsProps {
    project: Project;
    liveLinkUrl: string;
    isLiveLinkLoading: boolean;
    liveLinkProgress: string;
    onStart: (name: string) => void;
    onStop: (name: string) => void;
    onDelete: (name: string) => void;
    onStartLiveLink: (name: string) => void;
    onStopLiveLink: (name: string) => void;
    onOpenUrl: (url: string) => void;
    onBack: () => void;
}

import { LogViewer } from './LogViewer';
import { PhpConfigEditor } from './PhpConfigEditor';
import { ProjectSettings } from './ProjectSettings';

export function SiteDetails({
    project,
    liveLinkUrl,
    isLiveLinkLoading,
    liveLinkProgress,
    onStart,
    onStop,
    onDelete,
    onStartLiveLink,
    onStopLiveLink,
    onOpenUrl,
    onBack
}: SiteDetailsProps) {
    const { t } = useLanguage();
    const [showDbPass, setShowDbPass] = useState(false);
    const [isLogViewerOpen, setIsLogViewerOpen] = useState(false);
    const [dbConfig, setDbConfig] = useState<any>(null);
    const [projectSize, setProjectSize] = useState<string>("Hesaplanıyor...");
    const [activeTab, setActiveTab] = useState("overview");
    const [copiedField, setCopiedField] = useState<string>("");

    useEffect(() => {
        if (project.name) {
            // @ts-ignore
            window.go.main.App.GetProjectConfig(project.name).then((cfg: any) => {
                setDbConfig(cfg);
            });
            // @ts-ignore
            window.go.main.App.GetProjectSize(project.name).then((size: string) => {
                setProjectSize(size);
            });
        }
    }, [project.name]);

    const [actionLoading, setActionLoading] = useState(false);
    const [currentAction, setCurrentAction] = useState("");

    const handleQuickAction = async (label: string, args: string[]) => {
        setActionLoading(true);
        setCurrentAction(label);
        try {
            // @ts-ignore
            const result = await window.go.main.App.RunWpCli(project.name, args);
            alert(`${label} Başarılı:\n` + result);
        } catch (e) {
            alert(`${label} Başarısız:\n` + e);
        } finally {
            setActionLoading(false);
            setCurrentAction("");
        }
    };

    const copyToClipboard = (text: string, field: string) => {
        navigator.clipboard.writeText(text);
        setCopiedField(field);
        setTimeout(() => setCopiedField(""), 2000);
    };

    const dbUser = dbConfig?.database?.user || `user_${project.name}`;
    const dbPass = dbConfig?.database?.password || "";
    const dbName = dbConfig?.database?.name || `wp_${project.name}`;

    const parseSizeToMB = (str: string) => {
        const val = parseFloat(str);
        if (str.includes("GB")) return val * 1024;
        if (str.includes("KB")) return val / 1024;
        if (str.includes("MB")) return val;
        return 0;
    };
    const sizeInMB = parseSizeToMB(projectSize);
    const quotaMB = 5000;
    const usagePercent = Math.min((sizeInMB / quotaMB) * 100, 100);
    const strokeDashoffset = 264 - (264 * usagePercent) / 100;

    const isRunning = project.status === 'running';

    const tabItems = [
        { value: 'overview', label: t('overview') },
        { value: 'database', label: t('database') },
        { value: 'tools', label: t('tools') },
        { value: 'ssl', label: t('ssl') },
        { value: 'mail', label: t('mail') },
        { value: 'settings', label: t('settings') },
    ];

    return (
        <div className="flex-1 flex flex-col overflow-hidden bg-background/30 backdrop-blur-sm transition-colors duration-300 relative">
            {/* Ambient Background */}
            <div className="absolute top-0 right-0 w-[400px] h-[400px] bg-primary/[0.04] blur-[120px] rounded-full pointer-events-none -translate-y-1/3 translate-x-1/4" />

            {/* Header */}
            <header className="flex-1 flex flex-col min-h-0 px-8 pt-5 pb-2 relative z-10">
                {/* Breadcrumb */}
                <div className="flex items-center gap-2 mb-5 text-sm text-muted-foreground">
                    <button
                        onClick={onBack}
                        className="flex items-center gap-1.5 hover:text-primary transition-colors group"
                    >
                        <ArrowLeft className="w-3.5 h-3.5 group-hover:-translate-x-0.5 transition-transform" />
                        <span className="text-[13px]">{t('mySites')}</span>
                    </button>
                    <span className="opacity-20 text-xs">/</span>
                    <span className="text-foreground font-medium text-[13px]">{project.name}</span>
                </div>

                {/* Project Header */}
                <div className="flex items-start justify-between mb-6">
                    <div className="flex items-start gap-5">
                        <div className={cn(
                            "w-14 h-14 rounded-2xl flex items-center justify-center border transition-colors",
                            isRunning
                                ? "bg-emerald-500/10 border-emerald-500/15 text-emerald-500"
                                : "bg-primary/10 border-primary/15 text-primary"
                        )}>
                            <Globe className="w-7 h-7" />
                        </div>

                        <div className="space-y-1.5">
                            <h2 className="text-2xl font-bold text-foreground tracking-tight leading-none">{project.name}</h2>
                            <div className="flex items-center gap-3 text-sm">
                                <a
                                    href={`http://${project.domain}`}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="flex items-center gap-1 text-muted-foreground hover:text-primary transition-colors text-[13px]"
                                >
                                    <Globe className="w-3.5 h-3.5" />
                                    {project.domain}
                                </a>
                                <div className={cn(
                                    "flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold",
                                    isRunning
                                        ? "bg-emerald-500/10 text-emerald-500"
                                        : "bg-muted text-muted-foreground"
                                )}>
                                    <div className={cn(
                                        "w-1.5 h-1.5 rounded-full",
                                        isRunning ? "bg-emerald-500 pulse-glow" : "bg-muted-foreground/50"
                                    )} />
                                    {isRunning ? t('running') : t('stopped')}
                                </div>
                            </div>
                        </div>
                    </div>

                    <div className="flex gap-2">
                        {isRunning ? (
                            <Button
                                variant="outline"
                                size="sm"
                                className="border-red-500/20 text-red-400 hover:bg-red-500/10 hover:text-red-500 gap-1.5 rounded-lg h-9"
                                onClick={() => onStop(project.name)}
                            >
                                <Square className="w-3 h-3 fill-current" />
                                {t('stop')}
                            </Button>
                        ) : (
                            <Button
                                size="sm"
                                className="bg-emerald-500 hover:bg-emerald-600 text-white gap-1.5 rounded-lg h-9 shadow-md shadow-emerald-500/15"
                                onClick={() => onStart(project.name)}
                            >
                                <Play className="w-3 h-3 fill-current" />
                                {t('start')}
                            </Button>
                        )}
                        <Button
                            variant="ghost"
                            size="icon"
                            onClick={() => onDelete(project.name)}
                            className="hover:bg-red-500/10 hover:text-red-400 rounded-lg h-9 w-9 text-muted-foreground/40"
                        >
                            <Trash2 className="w-4 h-4" />
                        </Button>
                    </div>
                </div>

                {/* Quick Actions */}
                <div className="flex gap-3 mb-6">
                    <button
                        onClick={() => isRunning && onOpenUrl(`https://${project.domain}`)}
                        disabled={!isRunning}
                        className={cn(
                            "flex-1 py-3 px-5 rounded-xl font-semibold transition-all duration-200 flex items-center justify-center gap-2.5 text-sm group relative overflow-hidden",
                            isRunning
                                ? 'bg-gradient-to-r from-primary to-purple-600 text-white shadow-lg shadow-primary/20 hover:shadow-primary/30 hover:-translate-y-0.5 active:scale-[0.98]'
                                : 'bg-muted/50 text-muted-foreground/40 cursor-not-allowed'
                        )}
                    >
                        {isRunning && <div className="absolute inset-0 bg-white/10 opacity-0 group-hover:opacity-100 transition-opacity" />}
                        <Globe className="w-4 h-4" />
                        <span>{t('viewSite')}</span>
                        <ExternalLink className="w-3 h-3 opacity-50" />
                    </button>

                    <button
                        onClick={() => isRunning && onOpenUrl(`http://${project.domain}:${project.nginxPort}/wp-admin`)}
                        disabled={!isRunning}
                        className={cn(
                            "flex-1 py-3 px-5 rounded-xl font-semibold border transition-all duration-200 flex items-center justify-center gap-2.5 text-sm",
                            isRunning
                                ? 'bg-card/60 backdrop-blur-md border-border/50 hover:border-primary/20 text-foreground hover:shadow-md hover:-translate-y-0.5 active:scale-[0.98]'
                                : 'bg-muted/30 border-transparent text-muted-foreground/40 cursor-not-allowed'
                        )}
                    >
                        <LayoutDashboard className="w-4 h-4" />
                        <span>WP Admin</span>
                    </button>
                </div>

                {/* Live Link */}
                {isRunning && (
                    <div className="mb-6 rounded-xl border border-border/40 bg-card/30 backdrop-blur-md p-4 flex items-center justify-between">
                        <div className="flex items-center gap-4">
                            <div className="w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center">
                                <Globe className="w-5 h-5 text-primary" />
                            </div>
                            <div>
                                <h3 className="font-semibold text-sm text-foreground">{t('liveLink')}</h3>
                                <p className="text-xs text-muted-foreground/70">{t('liveLinkDesc')}</p>
                            </div>
                        </div>

                        <div className="flex items-center gap-2">
                            {liveLinkUrl ? (
                                <div className="flex items-center gap-1.5 bg-background/60 border border-border/40 rounded-lg pl-3 pr-1 py-1">
                                    <span className="text-xs font-mono text-muted-foreground select-all max-w-[140px] truncate">{liveLinkUrl}</span>
                                    <Button variant="ghost" size="icon" className="h-7 w-7 hover:text-primary" onClick={() => copyToClipboard(liveLinkUrl, 'livelink')}>
                                        {copiedField === 'livelink' ? <Check className="w-3 h-3 text-emerald-500" /> : <Copy className="w-3 h-3" />}
                                    </Button>
                                    <Dialog>
                                        <DialogTrigger asChild>
                                            <Button variant="ghost" size="icon" className="h-7 w-7 hover:text-primary text-muted-foreground">
                                                <QrCode className="w-3 h-3" />
                                            </Button>
                                        </DialogTrigger>
                                        <DialogContent className="sm:max-w-md bg-card border-border">
                                            <DialogHeader>
                                                <DialogTitle>{t('qrTitle')}</DialogTitle>
                                                <DialogDescription>
                                                    {t('qrDesc')}
                                                </DialogDescription>
                                            </DialogHeader>
                                            <div className="flex items-center justify-center p-6 bg-white rounded-xl">
                                                <QRCode value={liveLinkUrl} size={256} style={{ height: "auto", maxWidth: "100%", width: "100%" }} level="M" />
                                            </div>
                                        </DialogContent>
                                    </Dialog>
                                    <Button variant="ghost" size="icon" className="h-7 w-7 hover:text-red-400 text-muted-foreground hover:bg-red-500/10" onClick={() => onStopLiveLink(project.name)}>
                                        <X className="w-3 h-3" />
                                    </Button>
                                </div>
                            ) : (
                                <Button
                                    size="sm"
                                    disabled={isLiveLinkLoading}
                                    onClick={() => onStartLiveLink(project.name)}
                                    className="h-9 px-4 bg-primary/10 hover:bg-primary/15 text-primary border border-primary/20 rounded-lg font-medium text-xs"
                                >
                                    {isLiveLinkLoading ? (
                                        <span className="flex items-center gap-2">
                                            <RefreshCw className="w-3.5 h-3.5 animate-spin" />
                                            {liveLinkProgress || t('initializing')}
                                        </span>
                                    ) : (
                                        <span className="flex items-center gap-2"><Globe className="w-3.5 h-3.5" /> {t('startShare')}</span>
                                    )}
                                </Button>
                            )}
                        </div>
                    </div>
                )}

                {/* Tabs */}
                <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full flex-1 flex flex-col overflow-hidden min-h-0">
                    <div className="border-b border-border/30 mb-5 shrink-0">
                        <TabsList className="bg-transparent border-b border-transparent rounded-none w-full justify-start h-auto p-0 gap-6">
                            {tabItems.map((tab) => (
                                <TabsTrigger
                                    key={tab.value}
                                    value={tab.value}
                                    className="relative data-[state=active]:text-primary data-[state=active]:bg-transparent bg-transparent rounded-none px-0.5 py-3 text-[13px] font-medium text-muted-foreground hover:text-foreground transition-all group overflow-visible data-[state=active]:font-semibold"
                                >
                                    {tab.label}
                                    <span className="absolute bottom-0 left-0 w-full h-[2px] bg-primary scale-x-0 group-data-[state=active]:scale-x-100 transition-transform duration-300 origin-left rounded-full" />
                                </TabsTrigger>
                            ))}
                        </TabsList>
                    </div>

                    {/* Tab Contents */}
                    <div className="flex-1 overflow-y-auto custom-scroll pr-2 pb-4 min-h-0 h-full">
                        {/* Overview Tab */}
                        <TabsContent value="overview" className="mt-0 focus-visible:outline-none h-full">
                            <div className="grid grid-cols-2 gap-5">
                                {/* Server Environment */}
                                <motion.div initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.05 }}>
                                    <div className="glass-card rounded-2xl p-5 h-full">
                                        <h3 className="font-semibold mb-4 flex items-center text-foreground/70 uppercase text-[11px] tracking-wider">
                                            <Server className="w-3.5 h-3.5 mr-2 text-primary" />
                                            {t('serverEnv')}
                                        </h3>
                                        <div className="space-y-2 text-sm">
                                            {[
                                                { label: t('webServer'), value: 'Nginx' },
                                                { label: t('phpVersion'), value: project.phpVersion },
                                                { label: t('database'), value: 'MariaDB 10.6' },
                                                { label: t('wordpress'), value: '6.4.2' },
                                            ].map((item, i) => (
                                                <div key={i} className="flex justify-between p-2.5 rounded-lg bg-muted/30 hover:bg-muted/50 transition-colors">
                                                    <span className="text-muted-foreground text-[13px]">{item.label}</span>
                                                    <span className="text-foreground font-medium text-[13px]">{item.value}</span>
                                                </div>
                                            ))}
                                        </div>
                                    </div>
                                </motion.div>

                                {/* Disk Usage */}
                                <motion.div initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.1 }}>
                                    <div className="glass-card rounded-2xl p-5 flex flex-col items-center justify-center h-full">
                                        <h3 className="font-semibold mb-2 self-start flex items-center text-foreground/70 uppercase text-[11px] tracking-wider">
                                            <Database className="w-3.5 h-3.5 mr-2 text-primary" />
                                            {t('diskUsage')}
                                        </h3>
                                        <div className="relative w-32 h-32 flex items-center justify-center my-3">
                                            <svg className="w-full h-full transform -rotate-90" viewBox="0 0 100 100">
                                                <circle className="text-muted/50" strokeWidth="5" stroke="currentColor" fill="transparent" r="42" cx="50" cy="50" />
                                                <circle className="text-primary" strokeWidth="5" strokeDasharray="264" strokeDashoffset={strokeDashoffset} strokeLinecap="round" stroke="currentColor" fill="transparent" r="42" cx="50" cy="50">
                                                    <animate attributeName="stroke-dashoffset" from="264" to={strokeDashoffset} dur="1.5s" fill="freeze" />
                                                </circle>
                                            </svg>
                                            <div className="absolute text-center flex flex-col items-center">
                                                <div className="text-2xl font-bold text-foreground tracking-tight">{projectSize.split(' ')[0]}</div>
                                                <div className="text-muted-foreground text-[10px] font-semibold uppercase">{projectSize.split(' ')[1]}</div>
                                            </div>
                                        </div>
                                        <div className="w-full text-sm flex justify-between items-center bg-muted/30 p-2 px-3 rounded-lg">
                                            <span className="text-muted-foreground text-xs">Kullanım</span>
                                            <Badge variant="outline" className="border-primary/20 text-primary bg-primary/5 text-[10px]">{usagePercent.toFixed(1)}%</Badge>
                                        </div>
                                    </div>
                                </motion.div>

                                {/* Paths */}
                                <motion.div className="col-span-2" initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: 0.15 }}>
                                    <div className="glass-card rounded-2xl p-5">
                                        <h3 className="font-semibold mb-4 flex items-center text-foreground/70 uppercase text-[11px] tracking-wider">
                                            <Folder className="w-3.5 h-3.5 mr-2 text-primary" />
                                            {t('paths')}
                                        </h3>
                                        <div className="space-y-2 text-sm">
                                            <div className="flex justify-between items-center p-2.5 hover:bg-muted/30 rounded-lg transition-colors">
                                                <span className="text-muted-foreground text-[13px]">{t('projectPath')}</span>
                                                <div className="flex items-center gap-2">
                                                    <code className="bg-muted/50 px-2.5 py-1 rounded-md text-foreground font-mono text-xs">~/Local Sites/{project.name.toLowerCase().replace(/\s/g, '')}</code>
                                                    <Button variant="ghost" size="sm" className="h-7 w-7 p-0 hover:text-primary" title="Kopyala">
                                                        <Copy className="w-3.5 h-3.5" />
                                                    </Button>
                                                </div>
                                            </div>
                                            <div className="flex justify-between items-center p-2.5 hover:bg-muted/30 rounded-lg transition-colors">
                                                <span className="text-muted-foreground text-[13px]">{t('logs')}</span>
                                                <div className="flex items-center gap-2">
                                                    <Button
                                                        variant="secondary"
                                                        size="sm"
                                                        onClick={() => setIsLogViewerOpen(true)}
                                                        className="h-7 text-xs"
                                                    >
                                                        <FileText className="w-3 h-3 mr-1.5" />
                                                        {t('view')}
                                                    </Button>
                                                    <Button
                                                        variant="ghost"
                                                        size="sm"
                                                        onClick={() => onOpenUrl(`explorer /select,${project.domain}`)}
                                                        className="h-7 text-xs text-muted-foreground hover:text-foreground"
                                                    >
                                                        <Folder className="w-3 h-3 mr-1.5" />
                                                        {t('openInFolder')}
                                                    </Button>
                                                </div>
                                            </div>
                                        </div>
                                    </div>
                                </motion.div>

                                <LogViewer
                                    isOpen={isLogViewerOpen}
                                    onClose={() => setIsLogViewerOpen(false)}
                                    projectName={project.name}
                                />
                            </div>
                        </TabsContent>

                        {/* Database Tab */}
                        <TabsContent value="database" className="mt-0 focus-visible:outline-none">
                            <div className="max-w-3xl space-y-5">
                                <div className="glass-card rounded-2xl p-6">
                                    <div className="flex items-center justify-between mb-5">
                                        <div className="flex items-center gap-3">
                                            <div className="p-2 bg-blue-500/10 rounded-lg">
                                                <Database className="w-5 h-5 text-blue-500" />
                                            </div>
                                            <div>
                                                <h3 className="font-semibold text-foreground">{t('dbConnection')}</h3>
                                                <p className="text-xs text-muted-foreground">{t('dbAccess')}</p>
                                            </div>
                                        </div>
                                        <Button
                                            size="sm"
                                            className="gap-2 bg-blue-600 hover:bg-blue-700 text-white border-0 shadow-md shadow-blue-500/15 rounded-lg h-9"
                                            onClick={() => onOpenUrl(`http://${project.domain}/adminer.php?username=${dbUser}&db=${dbName}`)}
                                        >
                                            <Database className="w-3.5 h-3.5" />
                                            Adminer
                                        </Button>
                                    </div>
                                    <div className="grid grid-cols-2 gap-4">
                                        {[
                                            { label: t('dbName'), value: dbName, field: 'dbname' },
                                            { label: t('dbUser'), value: dbUser, field: 'dbuser' },
                                        ].map((item, i) => (
                                            <div key={i} className="space-y-1.5">
                                                <Label className="text-[11px] text-muted-foreground font-semibold uppercase tracking-wider">{item.label}</Label>
                                                <div className="flex items-center gap-2">
                                                    <Input value={item.value} readOnly className="bg-muted/30 border-border/50 text-foreground font-mono text-sm h-10" />
                                                    <Button variant="outline" size="icon" className="h-10 w-10 border-border/50 hover:text-primary shrink-0" onClick={() => copyToClipboard(item.value, item.field)}>
                                                        {copiedField === item.field ? <Check className="w-3.5 h-3.5 text-emerald-500" /> : <Copy className="w-3.5 h-3.5" />}
                                                    </Button>
                                                </div>
                                            </div>
                                        ))}

                                        <div className="space-y-1.5 col-span-2">
                                            <Label className="text-[11px] text-muted-foreground font-semibold uppercase tracking-wider">{t('password')}</Label>
                                            <div className="flex items-center gap-2">
                                                <div className="relative flex-1">
                                                    <Input type={showDbPass ? "text" : "password"} value={dbPass} readOnly className="bg-muted/30 border-border/50 text-foreground font-mono text-sm h-10 pr-10" />
                                                    <Button variant="ghost" size="icon" className="absolute right-1 top-1/2 -translate-y-1/2 h-8 w-8 hover:text-primary" onClick={() => setShowDbPass(!showDbPass)}>
                                                        {showDbPass ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
                                                    </Button>
                                                </div>
                                                <Button variant="outline" size="icon" className="h-10 w-10 border-border/50 hover:text-primary shrink-0" onClick={() => copyToClipboard(dbPass, 'dbpass')}>
                                                    {copiedField === 'dbpass' ? <Check className="w-3.5 h-3.5 text-emerald-500" /> : <Copy className="w-3.5 h-3.5" />}
                                                </Button>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </TabsContent>

                        {/* Tools Tab */}
                        <TabsContent value="tools" className="mt-0 focus-visible:outline-none space-y-5">
                            <div className="glass-card rounded-2xl p-5">
                                <h3 className="font-semibold mb-4 text-foreground flex items-center gap-2 text-sm">
                                    <Wrench className="w-4 h-4 text-primary" />
                                    {t('quickActions')}
                                </h3>
                                <div className="grid grid-cols-2 gap-3">
                                    <Button
                                        variant="outline"
                                        className="justify-start h-auto py-4 px-4 bg-card/40 border-border/30 hover:border-orange-500/30 hover:bg-orange-500/5 text-foreground group transition-all"
                                        onClick={() => handleQuickAction('Cache Flush', ['cache', 'flush'])}
                                        disabled={actionLoading}
                                    >
                                        <div className="w-9 h-9 rounded-lg bg-orange-500/10 flex items-center justify-center mr-3 group-hover:scale-105 transition-transform">
                                            {actionLoading && currentAction === 'Cache Flush' ? <RefreshCw className="w-4 h-4 text-orange-500 animate-spin" /> : <Wrench className="w-4 h-4 text-orange-500" />}
                                        </div>
                                        <div className="text-left">
                                            <p className="font-semibold text-sm">{t('clearCache')}</p>
                                            <p className="text-[11px] text-muted-foreground mt-0.5 font-mono">wp cache flush</p>
                                        </div>
                                    </Button>
                                    <Button
                                        variant="outline"
                                        className="justify-start h-auto py-4 px-4 bg-card/40 border-border/30 hover:border-blue-500/30 hover:bg-blue-500/5 text-foreground group transition-all"
                                        onClick={() => handleQuickAction('Update Plugins', ['plugin', 'update', '--all'])}
                                        disabled={actionLoading}
                                    >
                                        <div className="w-9 h-9 rounded-lg bg-blue-500/10 flex items-center justify-center mr-3 group-hover:scale-105 transition-transform">
                                            {actionLoading && currentAction === 'Update Plugins' ? <RefreshCw className="w-4 h-4 text-blue-500 animate-spin" /> : <RefreshCw className="w-4 h-4 text-blue-500" />}
                                        </div>
                                        <div className="text-left">
                                            <p className="font-semibold text-sm">{t('updatePlugins')}</p>
                                            <p className="text-[11px] text-muted-foreground mt-0.5 font-mono">wp plugin update --all</p>
                                        </div>
                                    </Button>
                                </div>
                            </div>
                            <PhpConfigEditor />
                        </TabsContent>

                        {/* SSL Tab */}
                        <TabsContent value="ssl" className="mt-0 focus-visible:outline-none">
                            <div className="glass-card rounded-2xl p-5">
                                <div className="flex items-center gap-5 p-6 bg-emerald-500/5 border border-emerald-500/10 rounded-xl relative overflow-hidden">
                                    <div className="absolute top-0 right-0 w-24 h-24 bg-emerald-500/10 blur-3xl rounded-full" />
                                    <div className="w-14 h-14 rounded-full bg-emerald-500/10 flex items-center justify-center shrink-0 border border-emerald-500/15">
                                        <ShieldCheck className="w-7 h-7 text-emerald-500" />
                                    </div>
                                    <div>
                                        <p className="font-bold text-lg text-emerald-500 tracking-tight">{t('sslActive')}</p>
                                        <p className="text-sm text-muted-foreground mt-1 mb-3">{t('sslDesc')}</p>
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            className="h-8 text-xs gap-1.5 border-emerald-500/20 hover:bg-emerald-500/10 hover:text-emerald-500 bg-emerald-500/5"
                                            onClick={() => onOpenUrl(`https://${project.domain}`)}
                                        >
                                            <ExternalLink className="w-3 h-3" />
                                            https://{project.domain}
                                        </Button>
                                    </div>
                                </div>
                            </div>
                        </TabsContent>

                        {/* Mail Tab */}
                        <TabsContent value="mail" className="mt-0 focus-visible:outline-none h-full">
                            <div className="glass-card rounded-2xl overflow-hidden h-[600px] flex flex-col">
                                <div className="p-3.5 border-b border-border/30 bg-muted/20 flex justify-between items-center">
                                    <div className="flex items-center gap-3">
                                        <div className="p-1.5 bg-primary/10 rounded-lg">
                                            <Mail className="w-4 h-4 text-primary" />
                                        </div>
                                        <div>
                                            <h3 className="font-semibold text-sm text-foreground">{t('mailCatcher')}</h3>
                                            <p className="text-[10px] text-muted-foreground">{t('mailDesc')}</p>
                                        </div>
                                    </div>
                                    <Button variant="outline" size="sm" onClick={() => onOpenUrl("http://localhost:8025")} className="text-xs h-7 gap-1.5 border-border/50">
                                        <ExternalLink className="w-3 h-3" />
                                        {t('openInBrowser')}
                                    </Button>
                                </div>
                                <div className="flex-1 bg-white relative">
                                    <iframe
                                        src="http://localhost:8025"
                                        className="w-full h-full border-none absolute inset-0"
                                        title="MailHog"
                                    />
                                </div>
                            </div>
                        </TabsContent>

                        {/* Settings Tab */}
                        <TabsContent value="settings" className="mt-0 focus-visible:outline-none">
                            <ProjectSettings
                                projectName={project.name}
                                onUpdate={() => { }}
                            />
                        </TabsContent>
                    </div>
                </Tabs>
            </header>
        </div>
    );
}
