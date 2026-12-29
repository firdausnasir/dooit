import type { VariantProps } from "class-variance-authority"
import { cva } from "class-variance-authority"

export { default as Button } from "./Button.vue"

export const buttonVariants = cva(
  "inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-md text-sm font-medium transition-[color,background-color,box-shadow,transform] duration-160 ease-(--ease-out) active:scale-[0.97] disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg:not([class*='size-'])]:size-4 shrink-0 [&_svg]:shrink-0 outline-none focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-3 aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive",
  {
    variants: {
      variant: {
        default:
          "bg-primary text-primary-foreground hover:bg-primary/90",
        destructive:
          "bg-destructive text-destructive-foreground hover:bg-destructive/90 focus-visible:ring-destructive/20 dark:focus-visible:ring-destructive/40",
        outline:
          "border bg-background shadow-xs hover:bg-accent hover:text-accent-foreground dark:bg-input/30 dark:border-input dark:hover:bg-input/50",
        secondary:
          "bg-secondary text-secondary-foreground hover:bg-secondary/80",
        ghost:
          "hover:bg-accent hover:text-accent-foreground dark:hover:bg-accent/50",
        neon:
          "bg-neon text-neon-foreground ring-1 ring-inset ring-neon-edge hover:bg-neon/90",
        frost:
          "frost text-ink-foreground hover:bg-white/14",
        ring:
          "border-2 border-foreground bg-card text-foreground hover:bg-accent",
        wait:
          "border-2 border-dashed border-quiet bg-transparent text-muted-foreground disabled:opacity-100",
        quiet:
          "text-foreground underline decoration-quiet underline-offset-4 hover:decoration-foreground",
        link: "text-primary underline-offset-4 hover:underline",
      },
      size: {
        "default": "h-9 px-4 py-2 has-[>svg]:px-3",
        "xs": "h-6 gap-1 rounded-md px-2 text-xs has-[>svg]:px-1.5 [&_svg:not([class*='size-'])]:size-3",
        "sm": "h-8 rounded-md gap-1.5 px-3 has-[>svg]:px-2.5",
        "lg": "h-13 rounded-full px-6 text-base font-semibold has-[>svg]:px-5",
        "xl": "h-14 rounded-full px-7 text-base font-semibold",
        "add": "h-12 rounded-full pr-5 pl-4 text-[15px] font-semibold",
        "pill": "h-11 rounded-full px-4 text-sm font-semibold",
        "text": "h-11 rounded-lg text-sm",
        "two": "min-h-15 w-full flex-col gap-0.5 rounded-full px-4 py-1 text-base leading-tight font-semibold tabular-nums whitespace-normal",
        "icon": "size-9",
        "icon-xs": "size-6 rounded-md [&_svg:not([class*='size-'])]:size-3",
        "icon-sm": "size-8",
        "icon-lg": "size-11",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  },
)
export type ButtonVariants = VariantProps<typeof buttonVariants>
