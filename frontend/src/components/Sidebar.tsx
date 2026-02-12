import {
    LayoutGrid,
    Settings,
    Globe,
    Sun,
    Moon,
    ChevronRight,
    Puzzle
} from 'lucide-react';
import logo from '../assets/logo.png';
import { cn } from "@/lib/utils";
import { useLanguage } from "@/lib/i18n";

interface SidebarProps {
    activeTab: string;
    onTabChange: (tab: string) => void;
    theme: 'dark' | 'light';
    toggleTheme: () => void;
}

export function Sidebar({ activeTab, onTabChange, theme, toggleTheme }: SidebarProps) {
    const { t } = useLanguage();

    const navItems = [
        { id: 'sites', label: t('sites'), icon: Globe },
        { id: 'templates', label: t('templates'), icon: LayoutGrid },
        { id: 'plugins', label: t('plugins'), icon: Puzzle },
        { id: 'settings', label: t('settings'), icon: Settings },
    ];

    return (
        <aside className="w-[260px] bg-sidebar/60 backdrop-blur-2xl border-r border-sidebar-border/50 flex flex-col shrink-0 transition-all duration-300 z-20 overflow-hidden relative">
            {/* Subtle gradient overlay */}
            <div className="absolute inset-0 bg-gradient-to-b from-primary/[0.03] via-transparent to-transparent pointer-events-none" />

            {/* Logo */}
            <div className="flex items-center px-5 pt-5 pb-6 relative z-10">
                <div className="relative shrink-0">
                    <img src={logo} alt="NovaWP" className="w-14 h-14 object-contain" />
                </div>
                <div className="flex flex-col justify-center -ml-1 select-none">
                    <h1 className="text-lg font-extrabold bg-clip-text text-transparent bg-gradient-to-r from-sidebar-foreground to-sidebar-foreground/70 tracking-tight leading-none">NovaWP</h1>
                    <span className="text-[0.6rem] font-medium text-muted-foreground/60 tracking-[0.12em] mt-1 uppercase">Local Dev Environment</span>
                </div>
            </div>

            {/* Navigation */}
            <nav className="flex-1 px-3 space-y-1 relative z-10">
                {navItems.map((item) => {
                    const Icon = item.icon;
                    const isActive = activeTab === item.id;
                    return (
                        <button
                            key={item.id}
                            onClick={() => onTabChange(item.id)}
                            className={cn(
                                "w-full flex items-center px-3.5 py-3 rounded-xl transition-all duration-200 group relative overflow-hidden outline-none focus-visible:ring-2 focus-visible:ring-primary/30",
                                isActive
                                    ? "bg-primary/10 text-primary font-semibold"
                                    : "text-muted-foreground hover:text-sidebar-foreground hover:bg-sidebar-accent/50"
                            )}
                        >
                            {isActive && (
                                <div className="absolute left-0 top-1/2 -translate-y-1/2 h-6 w-[3px] bg-primary rounded-r-full" />
                            )}
                            <Icon className={cn(
                                "w-[18px] h-[18px] mr-3 transition-all duration-200",
                                isActive ? "text-primary" : "group-hover:text-sidebar-foreground"
                            )} />
                            <span className="text-[13px] relative z-10">{item.label}</span>
                            {isActive && (
                                <ChevronRight className="w-3.5 h-3.5 ml-auto text-primary/50" />
                            )}
                        </button>
                    );
                })}
            </nav>

            {/* Bottom - Theme Toggle */}
            <div className="px-3 pb-4 pt-3 border-t border-sidebar-border/30 relative z-10">
                <button
                    onClick={toggleTheme}
                    className="w-full flex items-center px-3.5 py-2.5 text-muted-foreground hover:text-sidebar-foreground hover:bg-sidebar-accent/50 rounded-xl transition-all duration-200 group text-[13px] font-medium"
                >
                    {theme === 'dark' ?
                        <Sun className="w-[18px] h-[18px] mr-3 group-hover:text-amber-400 transition-colors duration-300" /> :
                        <Moon className="w-[18px] h-[18px] mr-3 group-hover:text-indigo-400 transition-colors duration-300" />
                    }
                    <span>{theme === 'dark' ? t('light') : t('dark')}</span>
                </button>
            </div>
        </aside>
    );
}
