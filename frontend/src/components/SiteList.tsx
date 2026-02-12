import { Play, Square, Globe, Plus, ExternalLink, ArrowRight } from 'lucide-react';
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { motion } from "framer-motion";
import { useLanguage } from "@/lib/i18n";

interface Project {
    name: string;
    type: string;
    domain: string;
    phpVersion: string;
    status: string;
    nginxPort: number;
}

interface SiteListProps {
    projects: Project[];
    selectedProject: Project | null;
    onSelectProject: (project: Project) => void;
    onStart: (name: string) => void;
    onStop: (name: string) => void;
    onCreateNew: () => void;
}

export function SiteList({
    projects,
    selectedProject,
    onSelectProject,
    onStart,
    onStop,
    onCreateNew
}: SiteListProps) {
    const { t } = useLanguage();
    const activeCount = projects.filter(p => p.status === 'running').length;

    const container = {
        hidden: { opacity: 0 },
        show: {
            opacity: 1,
            transition: { staggerChildren: 0.06 }
        }
    };

    const item = {
        hidden: { opacity: 0, y: 15, scale: 0.98 },
        show: { opacity: 1, y: 0, scale: 1, transition: { duration: 0.3, ease: [0.4, 0, 0.2, 1] as const } }
    };

    return (
        <div className="w-full h-full flex flex-col bg-background/30 backdrop-blur-sm transition-colors duration-300 relative overflow-hidden">
            {/* Background Ambience */}
            <div className="absolute top-0 left-0 w-full h-[250px] bg-gradient-to-b from-primary/[0.04] to-transparent pointer-events-none" />
            <div className="absolute bottom-0 right-0 w-80 h-80 bg-primary/[0.03] blur-[120px] rounded-full pointer-events-none translate-x-1/3 translate-y-1/3" />

            {/* Header Section */}
            <div className="px-8 pt-8 pb-2 relative z-10 shrink-0">
                <div className="flex justify-between items-end mb-8">
                    <div>
                        <h2 className="text-2xl font-bold tracking-tight text-foreground leading-tight mb-1.5">{t('mySites')}</h2>
                        <p className="text-muted-foreground text-sm">
                            <span className="text-foreground/80 font-medium">{t('projectCount', { count: projects.length })}</span>
                            {activeCount > 0 && (
                                <span className="ml-2 inline-flex items-center gap-1.5">
                                    <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse" />
                                    <span className="text-emerald-500 font-medium">{t('activeCount', { count: activeCount })}</span>
                                </span>
                            )}
                        </p>
                    </div>
                    <Button
                        onClick={onCreateNew}
                        className="rounded-xl shadow-md shadow-primary/15 bg-primary hover:bg-primary/90 text-primary-foreground font-semibold px-5 h-10 transition-all hover:shadow-lg hover:shadow-primary/20 active:scale-[0.97]"
                    >
                        <Plus className="w-4 h-4 mr-2" />
                        {t('newSite')}
                    </Button>
                </div>
            </div>

            {/* Grid Content */}
            <div className="flex-1 overflow-y-auto custom-scroll px-8 pb-8">
                <motion.div
                    variants={container}
                    initial="hidden"
                    animate="show"
                    className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5 max-w-[1600px] mx-auto"
                >
                    {projects.map((project) => {
                        const isRunning = project.status === 'running';

                        return (
                            <motion.div
                                key={project.name}
                                variants={item}
                                onClick={() => onSelectProject(project)}
                                className={cn(
                                    "group relative flex flex-col rounded-2xl overflow-hidden transition-all duration-300 cursor-pointer",
                                    "bg-card/50 backdrop-blur-md border hover:shadow-lg hover:shadow-black/5 hover:-translate-y-0.5",
                                    isRunning
                                        ? "border-emerald-500/15 hover:border-emerald-500/25"
                                        : "border-border/50 hover:border-primary/20"
                                )}
                            >
                                {/* Status Line */}
                                <div className={cn(
                                    "absolute top-0 left-0 right-0 h-[2px] transition-all duration-300",
                                    isRunning
                                        ? "bg-gradient-to-r from-emerald-500 via-emerald-400 to-emerald-500"
                                        : "bg-transparent group-hover:bg-primary/40"
                                )} />

                                {/* Card Content */}
                                <div className="p-5 pb-4 flex flex-col gap-3.5 relative">
                                    <div className="flex justify-between items-start">
                                        <div className={cn(
                                            "w-11 h-11 rounded-xl flex items-center justify-center transition-all duration-300",
                                            isRunning
                                                ? "bg-emerald-500/10 text-emerald-500"
                                                : "bg-muted/80 text-muted-foreground group-hover:bg-primary/10 group-hover:text-primary"
                                        )}>
                                            <Globe className="w-5 h-5" />
                                        </div>

                                        <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-all duration-200">
                                            {isRunning ? (
                                                <Button
                                                    size="icon"
                                                    variant="ghost"
                                                    className="h-8 w-8 text-red-400 hover:bg-red-500/10 hover:text-red-500 rounded-lg"
                                                    onClick={(e) => { e.stopPropagation(); onStop(project.name); }}
                                                    title={t('stop')}
                                                >
                                                    <Square className="w-3 h-3 fill-current" />
                                                </Button>
                                            ) : (
                                                <Button
                                                    size="icon"
                                                    variant="ghost"
                                                    className="h-8 w-8 text-emerald-500 hover:bg-emerald-500/10 hover:text-emerald-500 rounded-lg"
                                                    onClick={(e) => { e.stopPropagation(); onStart(project.name); }}
                                                    title={t('start')}
                                                >
                                                    <Play className="w-3 h-3 fill-current" />
                                                </Button>
                                            )}
                                        </div>
                                    </div>

                                    <div>
                                        <h3 className="font-semibold text-base text-foreground truncate group-hover:text-primary transition-colors duration-200">
                                            {project.name}
                                        </h3>
                                        <a
                                            href={`http://${project.domain}`}
                                            target="_blank"
                                            rel="noreferrer"
                                            onClick={(e) => e.stopPropagation()}
                                            className="text-xs text-muted-foreground/70 hover:text-primary flex items-center gap-1 mt-0.5 font-medium transition-colors"
                                        >
                                            {project.domain}
                                            <ExternalLink className="w-2.5 h-2.5" />
                                        </a>
                                    </div>
                                </div>

                                {/* Card Footer */}
                                <div className="px-5 py-3 border-t border-border/30 flex items-center justify-between text-xs font-medium text-muted-foreground/70">
                                    <div className="flex items-center gap-2.5">
                                        <span className={cn(
                                            "flex items-center gap-1.5 px-2 py-0.5 rounded-md",
                                            isRunning ? "text-emerald-500" : "text-muted-foreground/60"
                                        )}>
                                            <span className={cn(
                                                "w-1.5 h-1.5 rounded-full",
                                                isRunning ? "bg-emerald-500 pulse-glow" : "bg-muted-foreground/40"
                                            )} />
                                            {isRunning ? t('running') : t('stopped')}
                                        </span>
                                        <span className="text-muted-foreground/40">•</span>
                                        <span className="text-muted-foreground/50">PHP {project.phpVersion}</span>
                                    </div>

                                    <div className="opacity-0 group-hover:opacity-100 transition-all duration-200 translate-x-1 group-hover:translate-x-0">
                                        <span className="flex items-center gap-1 text-primary text-xs font-medium">
                                            {t('manage')} <ArrowRight className="w-3 h-3" />
                                        </span>
                                    </div>
                                </div>
                            </motion.div>
                        );
                    })}

                    {/* New Project Card */}
                    <motion.button
                        variants={item}
                        onClick={onCreateNew}
                        className="group flex flex-col items-center justify-center min-h-[200px] rounded-2xl border-2 border-dashed border-border/40 hover:border-primary/40 hover:bg-primary/[0.03] transition-all duration-300 cursor-pointer"
                    >
                        <div className="w-12 h-12 rounded-xl bg-muted/50 group-hover:bg-primary/10 flex items-center justify-center mb-3 transition-all duration-300 group-hover:scale-105">
                            <Plus className="w-6 h-6 text-muted-foreground/50 group-hover:text-primary transition-colors duration-300" />
                        </div>
                        <span className="text-sm font-medium text-muted-foreground/60 group-hover:text-primary transition-colors duration-300">{t('newProject')}</span>
                    </motion.button>
                </motion.div>
            </div>
        </div>
    );
}
