import * as React from 'react';
import {
    Select as SelectPrimitive,
    SelectContent as SelectContentPrimitive,
    SelectItem as SelectItemPrimitive,
    SelectItemIndicator as SelectItemIndicatorPrimitive,
    SelectTrigger as SelectTriggerPrimitive,
    SelectValue as SelectValuePrimitive,
} from '@ui-sdk/react/select';
import { CheckIcon, ChevronDownIcon } from 'lucide-react';
import { cn } from 'cn';

const Select = SelectPrimitive;

type WithNodeChildren<P> = Omit<P, 'children'> & { children?: React.ReactNode };

function SelectTrigger({
    className,
    children,
    ...props
}: WithNodeChildren<React.ComponentProps<typeof SelectTriggerPrimitive>>) {
    return (
        <SelectTriggerPrimitive
            className={cn(
                'flex h-8 w-full min-w-0 items-center justify-between gap-2 rounded-lg border border-input bg-transparent px-2.5 py-1 text-sm whitespace-nowrap transition-colors outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 dark:bg-input/30 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40',
                className,
            )}
            {...props}
        >
            {children}
            <ChevronDownIcon className="pointer-events-none size-4 opacity-50" />
        </SelectTriggerPrimitive>
    );
}

function SelectContent({ className, ...props }: React.ComponentProps<typeof SelectContentPrimitive>) {
    return (
        <SelectContentPrimitive
            className={cn(
                'z-50 max-h-72 min-w-(--anchor-width) overflow-y-auto rounded-lg bg-popover p-1 text-popover-foreground shadow-md ring-1 ring-foreground/10',
                className,
            )}
            {...props}
        />
    );
}

function SelectItem({
    className,
    children,
    ...props
}: WithNodeChildren<React.ComponentProps<typeof SelectItemPrimitive>>) {
    return (
        <SelectItemPrimitive
            className={cn(
                'relative flex w-full cursor-default items-center gap-2 rounded-md py-1.5 pr-8 pl-2 text-sm outline-none data-highlighted:bg-accent data-highlighted:text-accent-foreground data-disabled:opacity-50',
                className,
            )}
            {...props}
        >
            {children}
            <SelectItemIndicatorPrimitive className="absolute right-2 flex size-4 items-center justify-center">
                <CheckIcon className="size-4" />
            </SelectItemIndicatorPrimitive>
        </SelectItemPrimitive>
    );
}

export { Select, SelectContent, SelectItem, SelectTrigger, SelectValuePrimitive as SelectValue };
