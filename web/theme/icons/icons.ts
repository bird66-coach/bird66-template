// The icons a surface may draw: Phosphor's light weight, from the pinned package. The map is
// closed, and Icon.svelte renders only its strings. A surface that needs another icon adds
// its name here.
import microphone from '@phosphor-icons/core/assets/light/microphone-light.svg?raw';
import question from '@phosphor-icons/core/assets/light/question-light.svg?raw';
import user from '@phosphor-icons/core/assets/light/user-light.svg?raw';
import gear from '@phosphor-icons/core/assets/light/gear-light.svg?raw';

export const icons = { microphone, question, user, gear } as const;

export type IconName = keyof typeof icons;
