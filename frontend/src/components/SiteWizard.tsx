import { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
    ArrowLeft,
    ArrowRight,
    Check,
    Globe,
    User,
    Lock,
    Mail,
    Loader2,
    Sparkles,
    Server
} from 'lucide-react';
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { cn } from "@/lib/utils";
import { Template } from './Templates';
import { useLanguage } from "@/lib/i18n";

interface SiteWizardProps {
    onComplete: () => void;
    onCancel: () => void;
    createProject: (name: string, type: string, php: string, user: string, pass: string, email: string) => Promise<any>;
    template?: Template;
}

export function SiteWizard({ onComplete, onCancel, createProject, template }: SiteWizardProps) {
    const { t } = useLanguage();
    const [currentStep, setCurrentStep] = useState(template ? 2 : 1);
    const [isCreating, setIsCreating] = useState(false);
    const [projectType, setProjectType] = useState<'wordpress' | 'empty'>(template ? 'wordpress' : 'wordpress');
    const [siteName, setSiteName] = useState('');
    const [adminUser, setAdminUser] = useState('admin');
    const [adminPass, setAdminPass] = useState('');

    const domain = siteName ? `${siteName.toLowerCase().replace(/[^a-z0-9-]/g, '-')}.local` : '';
    const email = siteName ? `admin@${siteName.toLowerCase().replace(/[^a-z0-9-]/g, '-')}.local` : '';

    const steps = [
        { id: 1, title: t('projectType'), description: 'Proje türünü seçin' },
        { id: 2, title: t('domain'), description: 'Sitenizin adını belirleyin' },
        { id: 3, title: t('wordpress'), description: 'Admin bilgilerinizi girin' },
        { id: 4, title: t('create'), description: 'Ayarları onaylayın' },
    ];

    const canProceed = () => {
        if (currentStep === 2) return siteName.trim().length >= 2;
        if (currentStep === 3 && projectType === 'wordpress') return adminPass.trim().length >= 4;
        return true;
    };

    const handleNext = () => {
        if (!canProceed()) return;
        let nextStep = currentStep + 1;
        if (projectType === 'empty' && nextStep === 3) nextStep = 4;
        setCurrentStep(nextStep);
    };

    const handleBack = () => {
        if (currentStep > (template ? 2 : 1)) {
            let prevStep = currentStep - 1;
            if (projectType === 'empty' && prevStep === 3) prevStep = 2;
            setCurrentStep(prevStep);
        }
    };

    const handleCreate = async () => {
        setIsCreating(true);
        try {
            await createProject(
                siteName.toLowerCase().replace(/[^a-z0-9-]/g, '-'),
                projectType,
                '8.2',
                projectType === 'wordpress' ? adminUser : '',
                projectType === 'wordpress' ? adminPass : '',
                projectType === 'wordpress' ? email : ''
            );
            onComplete();
        } catch (e) {
            console.error(e);
            setIsCreating(false);
        }
    };

    const slideVariants = {
        enter: (direction: number) => ({ x: direction > 0 ? 60 : -60, opacity: 0 }),
        center: { x: 0, opacity: 1 },
        exit: (direction: number) => ({ x: direction < 0 ? 60 : -60, opacity: 0 }),
    };

    const visibleSteps = projectType === 'empty'
        ? steps.filter(s => s.id !== 3)
        : steps;

    return (
        <div className="fixed inset-0 bg-background/95 backdrop-blur-md z-50 flex animate-in fade-in duration-300">
            {/* Left Panel */}
            <div className="hidden lg:flex w-[42%] bg-sidebar/60 border-r border-sidebar-border/30 items-center justify-center p-10 relative overflow-hidden">
                <div className="absolute inset-0 bg-gradient-to-br from-primary/10 via-transparent to-purple-500/5" />
                <div className="absolute top-1/3 left-1/4 w-48 h-48 bg-primary/8 rounded-full blur-3xl" />
                <div className="absolute bottom-1/3 right-1/4 w-36 h-36 bg-purple-500/8 rounded-full blur-2xl" />

                <div className="relative z-10 text-center max-w-sm">
                    <motion.div
                        initial={{ scale: 0.9, opacity: 0 }}
                        animate={{ scale: 1, opacity: 1 }}
                        transition={{ duration: 0.4 }}
                        className="w-20 h-20 bg-gradient-to-br from-primary to-purple-600 rounded-2xl flex items-center justify-center mx-auto mb-6 shadow-xl shadow-primary/25"
                    >
                        <Server className="w-10 h-10 text-white" />
                    </motion.div>
                    <motion.h1
                        initial={{ y: 15, opacity: 0 }}
                        animate={{ y: 0, opacity: 1 }}
                        transition={{ delay: 0.15 }}
                        className="text-3xl font-bold tracking-tight mb-3 text-sidebar-foreground"
                    >
                        {template ? `${template.name}` : t('createProjectTitle')}
                    </motion.h1>
                    <motion.p
                        initial={{ y: 15, opacity: 0 }}
                        animate={{ y: 0, opacity: 1 }}
                        transition={{ delay: 0.25 }}
                        className="text-muted-foreground text-sm max-w-xs mx-auto"
                    >
                        {t('setupDesc')}
                    </motion.p>

                    {/* Step Indicator */}
                    <motion.div
                        initial={{ y: 15, opacity: 0 }}
                        animate={{ y: 0, opacity: 1 }}
                        transition={{ delay: 0.35 }}
                        className="flex justify-center gap-2 mt-10"
                    >
                        {visibleSteps.map((step, index) => (
                            <div key={step.id} className="flex items-center gap-2">
                                <div className={cn(
                                    "w-8 h-8 rounded-full flex items-center justify-center text-xs font-bold transition-all duration-300",
                                    currentStep === step.id
                                        ? "bg-primary text-primary-foreground shadow-lg shadow-primary/30 scale-110"
                                        : currentStep > step.id
                                            ? "bg-primary/70 text-primary-foreground"
                                            : "bg-muted/50 text-muted-foreground border border-border/30"
                                )}>
                                    {currentStep > step.id ? <Check className="w-4 h-4" /> : index + 1}
                                </div>
                                {index < visibleSteps.length - 1 && (
                                    <div className={cn(
                                        "w-8 h-[2px] transition-colors duration-300 rounded-full",
                                        currentStep > step.id ? "bg-primary/60" : "bg-border/50"
                                    )} />
                                )}
                            </div>
                        ))}
                    </motion.div>
                </div>
            </div>

            {/* Right Panel */}
            <div className="flex-1 flex flex-col bg-background">
                <div className="h-14 border-b border-border/30 flex items-center justify-between px-6">
                    <Button variant="ghost" size="sm" onClick={onCancel} className="gap-1.5 text-muted-foreground hover:text-foreground">
                        <ArrowLeft className="w-3.5 h-3.5" /> {t('cancel')}
                    </Button>
                </div>

                <div className="flex-1 flex items-center justify-center p-8">
                    <div className="w-full max-w-md">
                        <AnimatePresence mode="wait" custom={currentStep}>
                            {/* Step 1: Project Type */}
                            {currentStep === 1 && (
                                <motion.div
                                    key="step1" custom={1} variants={slideVariants}
                                    initial="enter" animate="center" exit="exit"
                                    transition={{ duration: 0.25, ease: "easeInOut" }}
                                    className="space-y-6"
                                >
                                    <div>
                                        <h2 className="text-xl font-bold mb-1 text-foreground">{t('projectType')}</h2>
                                        <p className="text-sm text-muted-foreground">Nasıl bir proje oluşturmak istiyorsunuz?</p>
                                    </div>

                                    <div className="grid grid-cols-1 gap-3">
                                        {[
                                            { type: 'wordpress' as const, label: t('wordpress'), desc: 'Otomatik WordPress kurulumu', color: 'blue', Icon: Globe },
                                            { type: 'empty' as const, label: t('emptyPhp'), desc: 'Sadece Nginx, PHP ve MySQL', color: 'orange', Icon: Server },
                                        ].map(({ type, label, desc, color, Icon }) => (
                                            <div
                                                key={type}
                                                onClick={() => setProjectType(type)}
                                                className={cn(
                                                    "p-5 rounded-xl border-2 cursor-pointer transition-all",
                                                    projectType === type
                                                        ? "border-primary bg-primary/5 shadow-sm"
                                                        : "border-border/40 hover:border-primary/20 hover:bg-card/50"
                                                )}
                                            >
                                                <div className="flex items-center gap-3">
                                                    <div className={`w-10 h-10 rounded-lg bg-${color}-500/10 flex items-center justify-center`}>
                                                        <Icon className={`w-5 h-5 text-${color}-500`} />
                                                    </div>
                                                    <div className="flex-1">
                                                        <h3 className="font-semibold text-foreground text-sm">{label}</h3>
                                                        <p className="text-xs text-muted-foreground">{desc}</p>
                                                    </div>
                                                    {projectType === type && <Check className="w-5 h-5 text-primary" />}
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                </motion.div>
                            )}

                            {/* Step 2: Site Name */}
                            {currentStep === 2 && (
                                <motion.div
                                    key="step2" custom={1} variants={slideVariants}
                                    initial="enter" animate="center" exit="exit"
                                    transition={{ duration: 0.25, ease: "easeInOut" }}
                                    className="space-y-6"
                                >
                                    <div>
                                        <h2 className="text-xl font-bold mb-1 text-foreground">{t('projectName')}</h2>
                                        <p className="text-sm text-muted-foreground">Projeniz için benzersiz bir isim seçin.</p>
                                    </div>

                                    <div className="space-y-4">
                                        <div className="space-y-2">
                                            <Label className="text-sm font-medium">{t('projectName')}</Label>
                                            <div className="relative">
                                                <Globe className="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
                                                <Input
                                                    placeholder="ornek-site"
                                                    value={siteName}
                                                    onChange={(e) => setSiteName(e.target.value)}
                                                    className="pl-11 h-12 text-base bg-muted/30 border-border/50 focus:border-primary"
                                                    autoFocus
                                                />
                                            </div>
                                        </div>

                                        {siteName && (
                                            <motion.div
                                                initial={{ opacity: 0, y: 8 }}
                                                animate={{ opacity: 1, y: 0 }}
                                                className="p-3.5 rounded-lg bg-primary/5 border border-primary/15"
                                            >
                                                <div className="flex items-center gap-3">
                                                    <div className="w-8 h-8 rounded-md bg-primary/15 flex items-center justify-center">
                                                        <Sparkles className="w-4 h-4 text-primary" />
                                                    </div>
                                                    <div>
                                                        <p className="text-[11px] text-muted-foreground">Erişim adresi:</p>
                                                        <p className="font-mono font-semibold text-sm text-primary">{domain}</p>
                                                    </div>
                                                </div>
                                            </motion.div>
                                        )}
                                    </div>
                                </motion.div>
                            )}

                            {/* Step 3: WordPress Credentials */}
                            {currentStep === 3 && projectType === 'wordpress' && (
                                <motion.div
                                    key="step3" custom={1} variants={slideVariants}
                                    initial="enter" animate="center" exit="exit"
                                    transition={{ duration: 0.25, ease: "easeInOut" }}
                                    className="space-y-6"
                                >
                                    <div>
                                        <h2 className="text-xl font-bold mb-1 text-foreground">{t('wordpress')} Hesabı</h2>
                                        <p className="text-sm text-muted-foreground">Admin paneline giriş bilgilerinizi belirleyin.</p>
                                    </div>

                                    <div className="space-y-4">
                                        <div className="space-y-2">
                                            <Label className="text-sm font-medium">{t('adminUser')}</Label>
                                            <div className="relative">
                                                <User className="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
                                                <Input
                                                    placeholder="admin"
                                                    value={adminUser}
                                                    onChange={(e) => setAdminUser(e.target.value)}
                                                    className="pl-11 h-11 bg-muted/30 border-border/50 focus:border-primary"
                                                />
                                            </div>
                                        </div>

                                        <div className="space-y-2">
                                            <Label className="text-sm font-medium">{t('adminPass')} *</Label>
                                            <div className="relative">
                                                <Lock className="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
                                                <Input
                                                    type="password"
                                                    placeholder="••••••••"
                                                    value={adminPass}
                                                    onChange={(e) => setAdminPass(e.target.value)}
                                                    className="pl-11 h-11 bg-muted/30 border-border/50 focus:border-primary"
                                                    autoFocus
                                                />
                                            </div>
                                            <p className="text-[11px] text-muted-foreground">En az 4 karakter</p>
                                        </div>

                                        <div className="space-y-2">
                                            <Label className="text-sm font-medium text-muted-foreground">E-posta (Otomatik)</Label>
                                            <div className="relative">
                                                <Mail className="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground/50" />
                                                <Input
                                                    value={email}
                                                    disabled
                                                    className="pl-11 h-11 bg-muted/20 border-border/30 text-muted-foreground"
                                                />
                                            </div>
                                        </div>
                                    </div>
                                </motion.div>
                            )}

                            {/* Step 4: Confirmation */}
                            {currentStep === 4 && (
                                <motion.div
                                    key="step4" custom={1} variants={slideVariants}
                                    initial="enter" animate="center" exit="exit"
                                    transition={{ duration: 0.25, ease: "easeInOut" }}
                                    className="space-y-6"
                                >
                                    <div className="text-center">
                                        <div className="w-14 h-14 bg-primary/15 rounded-xl flex items-center justify-center mx-auto mb-3">
                                            <Check className="w-7 h-7 text-primary" />
                                        </div>
                                        <h2 className="text-xl font-bold mb-1 text-foreground">Her Şey Hazır!</h2>
                                        <p className="text-sm text-muted-foreground">Ayarlarınızı kontrol edip oluşturun.</p>
                                    </div>

                                    <div className="rounded-xl border border-border/40 overflow-hidden">
                                        {[
                                            { label: t('projectType'), value: projectType === 'wordpress' ? 'WordPress' : 'Boş PHP' },
                                            { label: t('projectName'), value: siteName },
                                            { label: t('domain'), value: domain, mono: true },
                                            ...(projectType === 'wordpress' ? [
                                                { label: t('adminUser'), value: adminUser },
                                                { label: 'E-posta', value: email },
                                            ] : []),
                                        ].map((item, i) => (
                                            <div key={i} className="px-4 py-3 flex justify-between border-b border-border/20 last:border-b-0 hover:bg-muted/20 transition-colors">
                                                <span className="text-sm text-muted-foreground">{item.label}</span>
                                                <span className={cn("text-sm font-medium text-foreground", (item as any).mono && "font-mono text-primary")}>{item.value}</span>
                                            </div>
                                        ))}
                                    </div>

                                    <Button
                                        onClick={handleCreate}
                                        disabled={isCreating}
                                        className="w-full h-12 text-base bg-gradient-to-r from-primary to-purple-600 hover:opacity-90 shadow-lg shadow-primary/20 text-white border-0"
                                    >
                                        {isCreating ? (
                                            <><Loader2 className="w-4 h-4 mr-2 animate-spin" /> {t('initializing')}...</>
                                        ) : (
                                            <><Sparkles className="w-4 h-4 mr-2" /> {projectType === 'wordpress' ? t('create') : t('create')}</>
                                        )}
                                    </Button>
                                </motion.div>
                            )}
                        </AnimatePresence>
                    </div>
                </div>

                {/* Footer */}
                {currentStep < 4 && (
                    <div className="h-16 border-t border-border/30 flex items-center justify-between px-6 bg-background/50 backdrop-blur-sm">
                        <Button
                            variant="ghost"
                            size="sm"
                            onClick={handleBack}
                            disabled={currentStep === (template ? 2 : 1)}
                            className="gap-1.5"
                        >
                            <ArrowLeft className="w-3.5 h-3.5" /> {t('back')}
                        </Button>
                        <Button
                            size="sm"
                            onClick={handleNext}
                            disabled={!canProceed()}
                            className="gap-1.5 bg-primary hover:bg-primary/90 text-primary-foreground shadow-md"
                        >
                            İleri <ArrowRight className="w-3.5 h-3.5" />
                        </Button>
                    </div>
                )}
            </div>
        </div>
    );
}
