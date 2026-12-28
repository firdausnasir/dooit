import {
    BadgeHelp,
    Banknote,
    Bandage,
    BookOpen,
    CarFront,
    Clapperboard,
    CreditCard,
    Ellipsis,
    Gamepad2,
    HandHeart,
    History,
    Landmark,
    Plane,
    ShoppingBag,
    ShoppingCart,
    Zap,
} from '@lucide/vue';
import type { Component } from 'vue';

const CATEGORIES: Record<string, Component> = {
    Loans: Landmark,
    'Pay later and instalments': History,
    Giving: HandHeart,
    'Food and groceries': ShoppingCart,
    Health: Bandage,
    Bills: Zap,
    Subscriptions: Clapperboard,
    Transport: CarFront,
    Travel: Plane,
    Fun: Gamepad2,
    Education: BookOpen,
    Shopping: ShoppingBag,
    'Cash and transfers': Banknote,
    'Bank fees': Landmark,
};

export const iconOf = (category: string) => CATEGORIES[category] ?? Ellipsis;

export const cardIcon = (kind: string) => (kind === 'account' ? Landmark : CreditCard);

export const Ask = BadgeHelp;
