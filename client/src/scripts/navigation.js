export const NAVIGATE_EVENT = 'route-change'

export const ROUTE_RENDERED_EVENT = 'route-rendered'

export function navigate(path) {
    window.dispatchEvent(new CustomEvent(NAVIGATE_EVENT, { detail: { path } }))
}

export function isInternal(href) {
    try {
        return new URL(href, window.location.origin).origin === window.location.origin
    } catch {
        return false
    }
}

export function handleLinkClick(event, href) {
    if (event.defaultPrevented || event.button !== 0) return
    if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
    if (!href || !isInternal(href)) return

    event.preventDefault()

    const url = new URL(href, window.location.origin)
    navigate(url.pathname + url.search + url.hash)
}
