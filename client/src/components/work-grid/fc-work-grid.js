import '../work-card/fc-work-card.js'

const sheet = new CSSStyleSheet()

sheet.replaceSync(`
    :host {
        display: grid;
        gap: 1rem;
        grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
        width: 100%;
    }
`)

class WorkGrid extends HTMLElement {
    constructor() {
        super()

        const shadow = this.attachShadow({ mode: 'open' })

        shadow.adoptedStyleSheets = [sheet]
        this._works = []
    }

    get works() { return this._works }
    set works(value) {
        this._works = Array.isArray(value) ? value : []
        this._render()
    }

    _render() {
        const cards = this._works.map(work => {
            const card = document.createElement('fc-work-card')

            card.to = `/work/${encodeURIComponent(work.slug)}`
            card.heading = work.title
            card.src = work.cover?.src
            card.srcset = work.cover?.srcset

            return card
        })

        this.shadowRoot.replaceChildren(...cards)
    }
}

customElements.define('fc-work-grid', WorkGrid)
