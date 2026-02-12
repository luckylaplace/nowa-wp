import { motion } from 'framer-motion';
import { Construction, Sparkles } from 'lucide-react';

interface ComingSoonProps {
    title?: string;
    description?: string;
}

export function ComingSoon({ title = "Yakında", description = "Bu özellik geliştirme aşamasında." }: ComingSoonProps) {
    return (
        <motion.div
            initial={{ opacity: 0, scale: 0.98 }}
            animate={{ opacity: 1, scale: 1 }}
            className="flex-1 flex flex-col items-center justify-center gap-4 p-8 text-center"
        >
            <div className="relative">
                <div className="w-20 h-20 rounded-2xl bg-primary/10 flex items-center justify-center">
                    <Construction className="w-10 h-10 text-primary/60" />
                </div>
                <div className="absolute -top-1 -right-1 w-6 h-6 rounded-full bg-amber-500/15 flex items-center justify-center">
                    <Sparkles className="w-3 h-3 text-amber-500" />
                </div>
            </div>
            <div className="space-y-1.5">
                <h3 className="text-lg font-bold text-foreground">{title}</h3>
                <p className="text-muted-foreground text-sm max-w-xs">{description}</p>
            </div>
        </motion.div>
    );
}
