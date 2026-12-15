// Real Minecraft blocks for the default instance pictures. The textures come from the
// game the user already downloaded (see GetBlockTextures in app_textures.go); none are shipped.

/** One block drawn as an isometric cube: top face, left face, right (front) face. */
export interface Block {
  top: string
  left: string
  right: string
}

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

/** Tiled background behind the block, by loader. */
export const BACKGROUNDS: Record<string, string> = {
  vanilla: 'dirt',
  fabric: 'oak_planks',
  quilt: 'purpur_block',
  forge: 'deepslate_bricks',
  neoforge: 'stone_bricks',
}

export const ALL_TEXTURES = [
  ...new Set([...BLOCKS.flatMap((b) => [b.top, b.left, b.right]), ...Object.values(BACKGROUNDS), 'stone_bricks', 'dirt']),
]

export function hash(s: string): number {
  let h = 2166136261
  for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619)
  return h >>> 0
}

/** The block an instance shows by default; stable for its id. */
export function blockFor(id: string): Block {
  return BLOCKS[hash(id) % BLOCKS.length]
}
