import { Button as ButtonPrimitive } from "@base-ui/react/button"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "cn"

const buttonVariants = cva(
  "group/button inline-flex shrink-0 items-center justify-center rounded-full border border-transparent bg-clip-padding text-sm font-medium whitespace-nowrap transition-all outline-none select-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 active:not-aria-[haspopup]:translate-y-px disabled:pointer-events-none disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        default: "bg-primary text-primary-foreground hover:bg-[color-mix(in_oklch,var(--zellige),var(--ink)_14%)]",
        outline: "border-ink/25 bg-transparent hover:border-ink/60 hover:bg-panel aria-expanded:bg-panel",
        secondary: "bg-panel text-ink hover:bg-well aria-expanded:bg-well",
        soft: "bg-zellige-soft text-zellige-ink hover:bg-[color-mix(in_oklch,var(--zellige-soft),var(--zellige)_14%)]",
        ghost: "hover:bg-panel aria-expanded:bg-panel",
        /* Stands on photos, in both modes. */
        light: "bg-white text-[#0d2b22] hover:bg-white/88",
        destructive: "bg-bad-soft text-bad hover:bg-[color-mix(in_oklch,var(--bad-soft),var(--bad)_16%)]",
        link: "h-auto! rounded-sm p-0! text-zellige-ink underline underline-offset-4 decoration-zellige/35 hover:decoration-zellige",
      },
      size: {
        default: "h-10 gap-2 px-4.5",
        xs: "h-7 gap-1 px-3 text-xs [&_svg:not([class*='size-'])]:size-3",
        sm: "h-9 gap-1.5 px-3.5 text-[0.8125rem] [&_svg:not([class*='size-'])]:size-3.5",
        lg: "h-12 gap-2 px-6 text-[0.95rem]",
        icon: "size-10",
        "icon-xs": "size-7 [&_svg:not([class*='size-'])]:size-3.5",
        "icon-sm": "size-9",
        "icon-lg": "size-12",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
)

function Button({
  className,
  variant = "default",
  size = "default",
  ...props
}: ButtonPrimitive.Props & VariantProps<typeof buttonVariants>) {
  return (
    <ButtonPrimitive
      data-slot="button"
      className={cn(buttonVariants({ variant, size, className }))}
      {...props}
    />
  )
}

export { Button, buttonVariants }
