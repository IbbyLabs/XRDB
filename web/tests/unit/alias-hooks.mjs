// Resolves the app's "@/..." imports, and extensionless relative .ts imports, for node --test.
import { existsSync, statSync } from 'node:fs';
import { fileURLToPath, pathToFileURL } from 'node:url';

const ROOT = new URL('../../', import.meta.url);

function withExtension(url) {
  const path = fileURLToPath(url);
  if (existsSync(path) && statSync(path).isFile()) return url;
  for (const ext of ['.ts', '.tsx', '/index.ts']) if (existsSync(path + ext)) return pathToFileURL(path + ext).href;
  return url;
}

export async function resolve(specifier, context, next) {
  if (specifier.startsWith('@/')) return next(withExtension(new URL(specifier.slice(2), ROOT).href), context);
  if (specifier.startsWith('.') && context.parentURL?.startsWith('file:') && !/\.[cm]?[jt]sx?$|\.json$/.test(specifier)) {
    return next(withExtension(new URL(specifier, context.parentURL).href), context);
  }
  return next(specifier, context);
}
