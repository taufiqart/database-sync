import { type ClassValue, clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';

export function cn(...inputs: ClassValue[]) {
	return twMerge(clsx(inputs));
}

// Re-export type helpers used by shadcn-svelte
import type {
	WithElementRef as WithElementRefType,
	WithoutChild as WithoutChildType,
	WithoutChildrenOrChild as WithoutChildrenOrChildType
} from 'bits-ui';

export type WithElementRef<T, U extends HTMLElement = HTMLElement> = WithElementRefType<T, U>;
export type WithoutChild<T> = WithoutChildType<T>;
export type WithoutChildrenOrChild<T> = WithoutChildrenOrChildType<T>;
