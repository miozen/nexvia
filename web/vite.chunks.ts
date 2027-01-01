// Keep framework and third-party modules in stable chunks across both builds.
export function vendorChunk(id: string): string | undefined {
  if (!id.includes('/node_modules/')) return
  if (/\/node_modules\/(?:vue|@vue\/[^/]+)\//.test(id)) return 'vue-runtime'
  if (id.includes('/node_modules/element-plus/')) return 'element-plus'
  return 'vendor'
}
