import { useState, useEffect, useRef } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import { X, Copy, RefreshCw, AlertCircle, FileText, Server, Check } from 'lucide-react';
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

interface LogViewerProps {
    isOpen: boolean;
    onClose: () => void;
    projectName: string;
}

type LogType = 'nginx-access' | 'nginx-error' | 'php';

export function LogViewer({ isOpen, onClose, projectName }: LogViewerProps) {
    const [selectedLog, setSelectedLog] = useState<LogType>('nginx-error');
    const [logs, setLogs] = useState<string[]>([]);
    const [loading, setLoading] = useState(false);
    const [copied, setCopied] = useState(false);
    const scrollRef = useRef<HTMLDivElement>(null);

    const logTypes: { value: LogType; label: string }[] = [
        { value: 'nginx-access', label: 'Nginx Access' },
        { value: 'nginx-error', label: 'Nginx Error' },
        { value: 'php', label: 'PHP' },
    ];

    const fetchLogs = async () => {
        setLoading(true);
        try {
            // @ts-ignore
            const content = await window.go.main.App.GetLogs(projectName, selectedLog);
            setLogs(content ? content.split('\n') : ['Log dosyası boş veya bulunamadı.']);
        } catch {
            setLogs(['Log dosyası okunamadı.']);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        if (isOpen) fetchLogs();
    }, [isOpen, selectedLog]);

    useEffect(() => {
        if (scrollRef.current) scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }, [logs]);

    const copyLogs = () => {
        navigator.clipboard.writeText(logs.join('\n'));
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
    };

    if (!isOpen) return null;

    return (
        <AnimatePresence>
            <motion.div
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                exit={{ opacity: 0 }}
                className="fixed inset-0 bg-background/80 backdrop-blur-md z-50 flex items-center justify-center p-6"
                onClick={onClose}
            >
                <motion.div
                    initial={{ scale: 0.95, opacity: 0 }}
                    animate={{ scale: 1, opacity: 1 }}
                    exit={{ scale: 0.95, opacity: 0 }}
                    transition={{ duration: 0.2 }}
                    className="w-full max-w-4xl h-[75vh] bg-card rounded-2xl border border-border/40 shadow-2xl flex flex-col overflow-hidden"
                    onClick={(e) => e.stopPropagation()}
                >
                    {/* Header */}
                    <div className="flex items-center justify-between px-5 h-14 border-b border-border/30 bg-muted/20">
                        <div className="flex items-center gap-3">
                            <div className="p-1.5 bg-primary/10 rounded-lg">
                                <FileText className="w-4 h-4 text-primary" />
                            </div>
                            <h2 className="font-semibold text-sm text-foreground">Loglar — {projectName}</h2>
                        </div>
                        <div className="flex items-center gap-1">
                            <Button variant="ghost" size="icon" onClick={copyLogs} className="h-8 w-8 hover:text-primary">
                                {copied ? <Check className="w-3.5 h-3.5 text-emerald-500" /> : <Copy className="w-3.5 h-3.5" />}
                            </Button>
                            <Button variant="ghost" size="icon" onClick={fetchLogs} className="h-8 w-8 hover:text-primary">
                                <RefreshCw className={cn("w-3.5 h-3.5", loading && "animate-spin")} />
                            </Button>
                            <Button variant="ghost" size="icon" onClick={onClose} className="h-8 w-8 hover:text-destructive">
                                <X className="w-3.5 h-3.5" />
                            </Button>
                        </div>
                    </div>

                    {/* Log Type Tabs */}
                    <div className="flex gap-1 px-5 py-2.5 bg-muted/10 border-b border-border/20">
                        {logTypes.map((type) => (
                            <button
                                key={type.value}
                                onClick={() => setSelectedLog(type.value)}
                                className={cn(
                                    "px-3 py-1.5 text-xs font-medium rounded-lg transition-all",
                                    selectedLog === type.value
                                        ? "bg-primary/10 text-primary"
                                        : "text-muted-foreground hover:text-foreground hover:bg-muted/50"
                                )}
                            >
                                {type.label}
                            </button>
                        ))}
                    </div>

                    {/* Log Content */}
                    <div
                        ref={scrollRef}
                        className="flex-1 overflow-y-auto custom-scroll bg-[#0d1117] p-4 font-mono text-xs leading-relaxed"
                    >
                        {loading ? (
                            <div className="flex items-center justify-center h-full text-muted-foreground gap-2">
                                <RefreshCw className="w-4 h-4 animate-spin" /> Yükleniyor...
                            </div>
                        ) : (
                            logs.map((line, i) => (
                                <div
                                    key={i}
                                    className={cn(
                                        "py-0.5 pl-12 pr-2 relative hover:bg-white/5 transition-colors rounded-sm",
                                        line.toLowerCase().includes('error') && "text-red-400/90",
                                        line.toLowerCase().includes('warning') && "text-yellow-400/80",
                                    )}
                                >
                                    <span className="absolute left-0 w-10 text-right text-white/15 tabular-nums select-none">{i + 1}</span>
                                    <span className="text-gray-300/80 select-all break-all whitespace-pre-wrap">{line}</span>
                                </div>
                            ))
                        )}
                    </div>

                    {/* Footer */}
                    <div className="h-9 flex items-center px-5 text-xs text-muted-foreground border-t border-border/20 bg-muted/10 gap-3">
                        <Server className="w-3 h-3" />
                        <span>{logs.length} satır</span>
                    </div>
                </motion.div>
            </motion.div>
        </AnimatePresence>
    );
}
