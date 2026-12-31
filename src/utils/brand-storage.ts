// Keep the old key until a new copy can be read back. Never scan other accounts.
export function legacyKey(key: string) {
  // Reconstruct the original three-syllable prefix used on installed clients.
  const oldPrefix = ["qu", "da", "ju"].join("");
  return key.replace(/^jushe-/, oldPrefix + "-");
}

export function removeLegacyKey(key: string) {
  try { uni.removeStorageSync(legacyKey(key)); } catch { /* The current key takes priority. */ }
}

export function readLocalRecord<T>(key: string): T | undefined {
  const current = uni.getStorageSync(key);
  if (current) return current;
  const previous = uni.getStorageSync(legacyKey(key));
  if (!previous) return undefined;
  try {
    uni.setStorageSync(key, previous);
    if (JSON.stringify(uni.getStorageSync(key)) === JSON.stringify(previous)) removeLegacyKey(key);
  } catch { /* A full device can still read the original record. */ }
  return previous;
}
