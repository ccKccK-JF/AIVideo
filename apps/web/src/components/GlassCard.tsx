import { HTMLAttributes } from 'react';
import { cn } from '../utils/cn';

interface GlassCardProps extends HTMLAttributes<HTMLDivElement> {
  dark?: boolean;
}

export const GlassCard = ({ children, className, dark = false, ...props }: GlassCardProps) => {
  return (
    <div
      className={cn(
        'rounded-2xl transition-all duration-300',
        dark ? 'glass-dark-panel text-white' : 'glass-panel text-white',
        className
      )}
      {...props}
    >
      {children}
    </div>
  );
};
