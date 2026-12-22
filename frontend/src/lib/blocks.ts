// Real Minecraft blocks for the default instance pictures. The textures come from the
// game the user already downloaded (see GetBlockTextures in app_textures.go); none are shipped.

/** One block drawn as an isometric cube: top face, left face, right (front) face. */
export interface Block {
  top: string
  left: string
  right: string
}

export type Theme = 'workshop' | 'dark' | 'bside'

const same = (name: string): Block => ({ top: name, left: name, right: name })
const pillar = (top: string, side: string, front = side): Block => ({ top, left: side, right: front })

export const BLOCKS: Block[] = [
  { top: 'crafting_table_top', left: 'crafting_table_side', right: 'crafting_table_front' },
  { top: 'oak_planks', left: 'bookshelf', right: 'bookshelf' },
  { top: 'tnt_top', left: 'tnt_side', right: 'tnt_side' },
  { top: 'furnace_top', left: 'furnace_side', right: 'furnace_front' },
  { top: 'grass_block_top', left: 'grass_block_side', right: 'grass_block_side' },
  { top: 'oak_log_top', left: 'oak_log', right: 'oak_log' },
  { top: 'pumpkin_top', left: 'pumpkin_side', right: 'carved_pumpkin' },
  { top: 'jukebox_top', left: 'jukebox_side', right: 'jukebox_side' },
  { top: 'diamond_ore', left: 'diamond_ore', right: 'diamond_ore' },
  { top: 'melon_top', left: 'melon_side', right: 'melon_side' },
  { top: 'emerald_block', left: 'emerald_block', right: 'emerald_block' },
  { top: 'smithing_table_top', left: 'smithing_table_side', right: 'smithing_table_front' },
]

/** The same twelve places in the other themes: an instance keeps its place and changes block. */
const DARK_BLOCKS: Block[] = [
  pillar('blast_furnace_top', 'blast_furnace_side', 'blast_furnace_front'),
  pillar('chiseled_bookshelf_top', 'chiseled_bookshelf_side', 'chiseled_bookshelf_occupied'),
  pillar('respawn_anchor_top_off', 'respawn_anchor_side4'),
  pillar('ancient_debris_top', 'ancient_debris_side'),
  pillar('sculk_catalyst_top', 'sculk_catalyst_side'),
  pillar('reinforced_deepslate_top', 'reinforced_deepslate_side'),
  same('gilded_blackstone'),
  pillar('lodestone_top', 'lodestone_side'),
  same('deepslate_diamond_ore'),
  same('crying_obsidian'),
  same('deepslate_emerald_ore'),
  same('amethyst_block'),
]
/** B-side alternates light and dark blocks; the cover behind is the opposite colour. */
const BSIDE_BLOCKS: Block[] = [
  pillar('quartz_block_top', 'quartz_block_side'),
  same('obsidian'),
  pillar('bone_block_top', 'bone_block_side'),
  same('coal_block'),
  same('snow'),
  pillar('blackstone_top', 'blackstone'),
  same('iron_block'),
  same('polished_blackstone_bricks'),
  same('calcite'),
  same('netherite_block'),
  pillar('chiseled_quartz_block_top', 'chiseled_quartz_block'),
  pillar('polished_basalt_top', 'polished_basalt_side'),
]
const SETS: Record<Theme, Block[]> = { workshop: BLOCKS, dark: DARK_BLOCKS, bside: BSIDE_BLOCKS }

/** Tiled background behind the block, by loader. */
export const BACKGROUNDS: Record<string, string> = {
  vanilla: 'dirt',
  fabric: 'oak_planks',
  quilt: 'purpur_block',
  forge: 'deepslate_bricks',
  neoforge: 'stone_bricks',
}

const DARK_BACKGROUNDS: Record<string, string> = {
  vanilla: 'cobbled_deepslate',
  fabric: 'deepslate_tiles',
  quilt: 'obsidian',
  forge: 'polished_blackstone_bricks',
  neoforge: 'blackstone',
}

export const ALL_TEXTURES = [
  ...new Set([
    ...Object.values(SETS).flatMap((set) => set.flatMap((b) => [b.top, b.left, b.right])),
    ...Object.values(BACKGROUNDS), ...Object.values(DARK_BACKGROUNDS), 'stone_bricks', 'dirt']),
]

export function hash(s: string): number {
  let h = 2166136261
  for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619)
  return h >>> 0
}

/** The block an instance shows by default; stable for its id, one per theme. */
export function blockFor(id: string, theme: Theme): Block {
  return SETS[theme][hash(id) % BLOCKS.length]
}

/** The tile behind it. B-side has none: its covers are one flat colour. */
export function backgroundFor(loader: string, theme: Theme): string {
  if (theme === 'bside') return ''
  return (theme === 'dark' ? DARK_BACKGROUNDS : BACKGROUNDS)[loader] ?? 'dirt'
}

/** B-side: a dark block goes on a white cover, a light one on a black cover. */
export const isLightCover = (id: string) => (hash(id) % BLOCKS.length) % 2 === 1
