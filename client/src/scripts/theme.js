const ThemeManager = {
    themes: ['light', 'dim', 'dark'],
    labels: { light: 'Light', dim: 'Dim', dark: 'Dark' },
    storageKey: 'app-theme',
    defaultTheme: 'dark',

    get current() {
        return document.documentElement.getAttribute('data-theme') || this.defaultTheme
    },

    setTheme(themeName) {
        if (!this.themes.includes(themeName)) return

        document.documentElement.setAttribute('data-theme', themeName)

        // Storage can be blocked (private mode, site settings). The theme still applies; it just
        // isn't remembered on the next visit, so there's nothing to show or log.
        try {
            localStorage.setItem(this.storageKey, themeName)
        } catch {}

        window.dispatchEvent(new CustomEvent('theme-change', { detail: { theme: themeName } }))
    },

    cycle() {
        const index = this.themes.indexOf(this.current)
        this.setTheme(this.themes[(index + 1) % this.themes.length])
    },

    init() {
        let savedTheme = null

        // Same as in setTheme: without storage, the default theme is used
        try {
            savedTheme = localStorage.getItem(this.storageKey)
        } catch {
            savedTheme = null
        }

        this.setTheme(savedTheme || this.defaultTheme)
    }
}

window.ThemeManager = ThemeManager
ThemeManager.init()
