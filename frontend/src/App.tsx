import { useState, useEffect } from 'react';
import { motion } from 'framer-motion';
import {
  Minus,
  Square,
  X,
  Server,
  Sun,
  Moon,
  AlertTriangle,
  Loader2
} from 'lucide-react';

import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription, DialogFooter } from "@/components/ui/dialog";
import appIcon from './assets/app-icon.ico';
import { SiteWizard } from "@/components/SiteWizard";
import { Sidebar } from "@/components/Sidebar";
import { SiteList } from "@/components/SiteList";
import { SiteDetails } from "@/components/SiteDetails";
import { Settings } from "@/components/Settings";
import { ComingSoon } from "@/components/ComingSoon";
import { LanguageProvider, useLanguage } from "@/lib/i18n";

// --- Types ---
export interface Project {
  name: string;
  type: string;
  domain: string;
  phpVersion: string;
  status: string;
  nginxPort: number;
}

// --- Wails Logic ---
const isWailsReady = () => typeof window !== 'undefined' && (window as any).go?.main?.App;
const waitForWails = (timeout = 60000): Promise<boolean> => {
  return new Promise((resolve) => {
    if (isWailsReady()) { resolve(true); return; }
    const startTime = Date.now();
    const check = () => {
      if (isWailsReady()) { resolve(true); }
      else if (Date.now() - startTime > timeout) { resolve(false); }
      else { setTimeout(check, 100); }
    };
    check();
  });
};
const wailsCall = async <T,>(fnName: string, args: any[] = [], fallback: T): Promise<T> => {
  try {
    const ready = await waitForWails(3000);
    if (!ready) return fallback;
    const fn = (window as any).go?.main?.App?.[fnName];
    if (typeof fn === 'function') return await fn(...args);
    return fallback;
  } catch (e) { return fallback; }
};

const ListProjects = () => wailsCall<any[]>('ListProjects', [], []);
const CreateProject = (name: string, type: string, php: string, user: string, pass: string, email: string, templateID: string) => wailsCall('CreateProject', [name, type, php, user, pass, email, templateID], null);
const DeleteProject = (name: string) => wailsCall('DeleteProject', [name], undefined);
const StartProject = (name: string) => wailsCall('StartProject', [name], undefined);
const StopProject = (name: string) => wailsCall('StopProject', [name], undefined);
const GetSetupStatus = () => wailsCall('GetSetupStatus', [], { setupComplete: false });
const RunSetup = (v: string) => wailsCall('RunSetup', [v], undefined);
const InitializeServices = () => wailsCall('InitializeServices', [], undefined);
const StartLiveLink = (name: string) => wailsCall('StartLiveLink', [name], "");
const StopLiveLink = (name: string) => wailsCall('StopLiveLink', [name], undefined);
const GetLiveLinkStatus = (name: string) => wailsCall('GetLiveLinkStatus', [name], "");
const RunWpCli = (name: string, args: string[]) => wailsCall('RunWpCli', [name, args], "");


// --- TitleBar Component ---
function TitleBar({ theme, toggleTheme }: { theme: 'dark' | 'light', toggleTheme: () => void }) {
  const quit = () => (window as any).runtime?.Quit?.();
  const minimize = () => (window as any).runtime?.WindowMinimise?.();
  const maximize = () => (window as any).runtime?.WindowToggleMaximise?.();
  const { t, lang, setLang } = useLanguage();

  const toggleLang = () => {
    setLang(lang === 'tr' ? 'en' : 'tr');
  }

  return (
    <div className="h-10 flex items-center justify-between bg-sidebar/80 backdrop-blur-xl border-b border-sidebar-border/50 select-none text-muted-foreground transition-colors duration-300" style={{ "--wails-draggable": "drag" } as any}>
      <div className="flex items-center gap-2.5 px-4">
        <img src={appIcon} alt="NovaWP" className="w-5 h-5 object-contain" />
        <span className="text-[13px] font-semibold text-sidebar-foreground/80 leading-none tracking-tight">NovaWP</span>
      </div>
      <div className="flex items-center" style={{ "--wails-draggable": "no-drag" } as any}>
        <button
          onClick={toggleLang}
          className="h-10 px-3 text-xs font-medium flex items-center justify-center hover:bg-sidebar-accent/60 text-muted-foreground/60 hover:text-sidebar-foreground transition-all duration-200"
        >
          {lang.toUpperCase()}
        </button>
        <button
          onClick={toggleTheme}
          className="h-10 w-10 flex items-center justify-center hover:bg-sidebar-accent/60 text-muted-foreground/60 hover:text-sidebar-foreground transition-all duration-200"
          title={theme === 'dark' ? t('lightMode') : t('darkMode')}
        >
          {theme === 'dark' ? <Sun className="w-3.5 h-3.5" /> : <Moon className="w-3.5 h-3.5" />}
        </button>
        <button onClick={minimize} className="h-10 w-11 flex items-center justify-center hover:bg-sidebar-accent/60 text-muted-foreground/60 hover:text-sidebar-foreground transition-all duration-200">
          <Minus className="w-3.5 h-3.5" />
        </button>
        <button onClick={maximize} className="h-10 w-11 flex items-center justify-center hover:bg-sidebar-accent/60 text-muted-foreground/60 hover:text-sidebar-foreground transition-all duration-200">
          <Square className="w-3 h-3" />
        </button>
        <button onClick={quit} className="h-10 w-11 flex items-center justify-center text-muted-foreground/60 hover:bg-red-500/90 hover:text-white transition-all duration-200">
          <X className="w-3.5 h-3.5" />
        </button>
      </div>
    </div>
  );
}

// --- Setup Wizard ---
function SetupWizard({ onComplete }: { onComplete: () => void }) {
  const [installing, setInstalling] = useState(false);
  const [progress, setProgress] = useState('Initializing...');
  const { t } = useLanguage();

  const handleStart = async () => {
    setInstalling(true);
    setProgress(t('initializing'));
    try { await RunSetup('8.2'); setTimeout(onComplete, 1000); }
    catch { setInstalling(false); }
  };

  useEffect(() => {
    if ((window as any).runtime?.EventsOn) (window as any).runtime.EventsOn('setup:progress', setProgress);
    return () => (window as any).runtime?.EventsOff?.('setup:progress');
  }, []);

  return (
    <div className="flex flex-col h-screen bg-background text-foreground relative overflow-hidden transition-colors duration-300">
      <div className="h-8 flex items-center justify-end bg-transparent absolute top-0 right-0 z-50 p-2" style={{ "--wails-draggable": "drag" } as any}>
      </div>
      <div className="flex-1 flex items-center justify-center relative bg-gradient-to-br from-primary/5 via-background to-background">
        <div className="text-center space-y-8 w-96 relative z-10 p-8 rounded-3xl border border-border/50 bg-card/80 backdrop-blur-xl shadow-2xl">
          <motion.div
            initial={{ scale: 0.8, opacity: 0, y: 20 }}
            animate={{ scale: 1, opacity: 1, y: 0 }}
            transition={{ type: "spring", stiffness: 200, damping: 20 }}
            className="w-24 h-24 bg-gradient-to-br from-primary to-purple-600 rounded-3xl flex items-center justify-center mx-auto shadow-lg rotate-3"
          >
            <Server className="text-white w-12 h-12" />
          </motion.div>
          <div>
            <h1 className="text-3xl font-bold tracking-tight text-foreground">{t('setupTitle')}</h1>
            <p className="text-muted-foreground mt-3 text-base">{t('setupDesc')}</p>
          </div>
          {installing ? (
            <div className="space-y-4">
              <div className="h-2 w-full bg-secondary rounded-full overflow-hidden">
                <motion.div
                  initial={{ x: '-100%' }}
                  animate={{ x: '100%' }}
                  transition={{ repeat: Infinity, duration: 1.2, ease: "linear" }}
                  className="h-full bg-gradient-to-r from-primary to-purple-600 w-1/2 rounded-full"
                />
              </div>
              <p className="text-xs font-mono uppercase tracking-widest text-primary font-semibold">{progress}</p>
            </div>
          ) : (
            <Button
              className="w-full h-14 text-lg font-medium bg-btn-primary-gradient hover:opacity-90 shadow-lg transition-all text-white border-0"
              onClick={handleStart}
            >
              {t('startSetup')}
            </Button>
          )}
        </div>
      </div>
    </div>
  );
}

function MainApp() {
  const [setupComplete, setSetupComplete] = useState<boolean | null>(null);
  const [projects, setProjects] = useState<Project[]>([]);
  const [selectedProject, setSelectedProject] = useState<Project | null>(null);
  const [showWizard, setShowWizard] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<string | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);
  const [activeTab, setActiveTab] = useState('sites');
  const [theme, setTheme] = useState<'dark' | 'light'>('dark');
  const [liveLinkUrl, setLiveLinkUrl] = useState<string>("");
  const [isLiveLinkLoading, setIsLiveLinkLoading] = useState(false);
  const [liveLinkProgress, setLiveLinkProgress] = useState("");
  const { t } = useLanguage();

  const toggleTheme = () => {
    setTheme(prev => prev === 'dark' ? 'light' : 'dark');
  };

  useEffect(() => {
    const root = window.document.documentElement;
    root.classList.remove('light', 'dark');
    root.classList.add(theme);
  }, [theme]);

  const refreshProjects = async () => {
    const list = await ListProjects();
    if (list) {
      setProjects(list);
      // Use functional update to avoid stale closure over selectedProject
      setSelectedProject(prev => {
        if (!prev) return null;
        const updated = list.find((p: Project) => p.name === prev.name);
        return updated || null;
      });
    }
  };

  useEffect(() => {
    GetSetupStatus().then(async (s: any) => {
      if (s?.setupComplete) {
        await InitializeServices();
        setSetupComplete(true);
        refreshProjects();
      } else {
        setSetupComplete(false);
      }
    });
    const itv = setInterval(refreshProjects, 2000);
    return () => clearInterval(itv);
  }, []);

  useEffect(() => {
    if (selectedProject && selectedProject.status === 'running') {
      GetLiveLinkStatus(selectedProject.name).then((url: any) => {
        if (typeof url === 'string') setLiveLinkUrl(url);
        else setLiveLinkUrl("");
      });
    } else {
      setLiveLinkUrl("");
    }
  }, [selectedProject]);


  const handleStart = async (name: string) => {
    await StartProject(name);
    // Refresh list and select the started project
    const list = await ListProjects();
    if (list) {
      setProjects(list);
      const started = list.find((p: Project) => p.name === name);
      if (started) {
        setSelectedProject(started);
        setActiveTab('sites');
      }
    }
  };
  const handleStop = async (name: string) => { await StopProject(name); refreshProjects(); };
  const handleDelete = async (name: string) => {
    setDeleteTarget(name);
  };

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    setIsDeleting(true);
    try {
      const nameToDelete = deleteTarget;

      // Immediately update UI state BEFORE backend call completes
      setSelectedProject(null);
      setProjects(prev => prev.filter(p => p.name !== nameToDelete));
      setDeleteTarget(null);

      // Now actually delete on backend
      await DeleteProject(nameToDelete);

      // Refresh from backend to ensure sync
      const list = await ListProjects();
      if (list) {
        setProjects(list);
      }
    } catch (e) {
      console.error(e);
      // Re-fetch on error to restore correct state
      const list = await ListProjects();
      if (list) setProjects(list);
    } finally {
      setIsDeleting(false);
    }
  };
  const openURL = (url: string) => (window as any).runtime?.BrowserOpenURL?.(url);

  const handleStartLiveLink = async (name: string) => {
    setIsLiveLinkLoading(true);
    setLiveLinkProgress(t('sharing'));
    try {
      const url = await StartLiveLink(name);
      if (url) setLiveLinkUrl(url as string);
      else alert(t('liveLinkError'));
    } catch (e) {
      alert(t('error') + ": " + e);
    }
    setIsLiveLinkLoading(false);
    setLiveLinkProgress("");
  };

  const handleStopLiveLink = async (name: string) => {
    setIsLiveLinkLoading(true);
    await StopLiveLink(name);
    setLiveLinkUrl("");
    setIsLiveLinkLoading(false);
  };

  const handleCreateProject = async (name: string, type: string, php: string, user: string, pass: string, email: string) => {
    await CreateProject(name, type, php, user, pass, email, "");
    refreshProjects();
  };


  if (setupComplete === null) return null;

  if (setupComplete === false) return (
    <div className="flex flex-col h-screen bg-background text-foreground relative overflow-hidden transition-colors duration-300">
      <TitleBar theme={theme} toggleTheme={toggleTheme} />
      <SetupWizard onComplete={() => setSetupComplete(true)} />
    </div>
  );

  return (
    <div className="flex flex-col h-screen bg-background text-foreground font-sans overflow-hidden transition-colors duration-300">
      <TitleBar theme={theme} toggleTheme={toggleTheme} />
      <div className="flex-1 flex overflow-hidden">
        <Sidebar activeTab={activeTab} onTabChange={setActiveTab} theme={theme} toggleTheme={toggleTheme} />

        <main className="flex-1 relative overflow-hidden flex flex-col">
          {activeTab === 'sites' ? (
            selectedProject ? (
              <SiteDetails
                project={selectedProject}
                onBack={() => setSelectedProject(null)}
                onStart={handleStart}
                onStop={handleStop}
                onDelete={handleDelete}
                liveLinkUrl={liveLinkUrl}
                isLiveLinkLoading={isLiveLinkLoading}
                liveLinkProgress={liveLinkProgress}
                onStartLiveLink={handleStartLiveLink}
                onStopLiveLink={handleStopLiveLink}
                onOpenUrl={openURL}
              />
            ) : (
              <SiteList
                projects={projects}
                selectedProject={selectedProject}
                onSelectProject={setSelectedProject}
                onCreateNew={() => setShowWizard(true)}
                onStart={handleStart}
                onStop={handleStop}
              />
            )
          ) : activeTab === 'templates' ? (
            <ComingSoon
              title={t('templatesTitle')}
              description={t('comingSoonDesc')}
            />
          ) : activeTab === 'plugins' ? (
            <ComingSoon
              title={t('plugins')}
              description={t('comingSoonDesc')}
            />
          ) : activeTab === 'settings' ? (
            <Settings theme={theme} toggleTheme={toggleTheme} getSetupStatus={GetSetupStatus} />
          ) : null}
        </main>
      </div>

      {(showWizard) && (
        <SiteWizard
          onComplete={() => {
            setShowWizard(false);
            refreshProjects();
          }}
          onCancel={() => {
            setShowWizard(false);
          }}
          createProject={handleCreateProject}
          template={undefined}
        />
      )}

      {/* Delete Confirmation Dialog */}
      <Dialog open={!!deleteTarget} onOpenChange={(open) => { if (!open && !isDeleting) setDeleteTarget(null); }}>
        <DialogContent className="sm:max-w-[420px] bg-card border-border/50 backdrop-blur-xl shadow-2xl p-0 overflow-hidden">
          <div className="p-6 pb-0">
            <div className="w-14 h-14 rounded-2xl bg-red-500/10 border border-red-500/15 flex items-center justify-center mx-auto mb-5">
              <AlertTriangle className="w-7 h-7 text-red-500" />
            </div>
            <DialogHeader className="text-center sm:text-center">
              <DialogTitle className="text-xl font-bold text-foreground tracking-tight">
                {t('deleteTitle')}
              </DialogTitle>
              <DialogDescription className="text-sm text-muted-foreground mt-2 leading-relaxed">
                {t('deleteDesc', { name: deleteTarget || '' })}
              </DialogDescription>
            </DialogHeader>
          </div>
          <DialogFooter className="p-5 pt-5 gap-2.5 sm:gap-2.5 border-t border-border/30 mt-5 bg-muted/20">
            <Button
              variant="outline"
              onClick={() => setDeleteTarget(null)}
              disabled={isDeleting}
              className="flex-1 h-10 rounded-lg border-border/50 hover:bg-muted/50 text-foreground font-medium"
            >
              {t('deleteCancel')}
            </Button>
            <Button
              onClick={confirmDelete}
              disabled={isDeleting}
              className="flex-1 h-10 rounded-lg bg-red-500 hover:bg-red-600 text-white font-medium shadow-md shadow-red-500/20 border-0 transition-all"
            >
              {isDeleting ? (
                <><Loader2 className="w-4 h-4 mr-2 animate-spin" /> {t('delete')}...</>
              ) : (
                t('deleteButton')
              )}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

// --- Main App ---
export default function App() {
  return (
    <LanguageProvider>
      <MainApp />
    </LanguageProvider>
  );
}
