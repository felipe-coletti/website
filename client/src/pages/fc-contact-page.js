import '../components/link/fc-link.js'
import { baseStyles, pageStyles } from '../styles/base.js'
import { api } from '../scripts/api.js'

const sheet = new CSSStyleSheet()

sheet.replaceSync(`
    .contacts {
        display: flex;
        flex-direction: column;
        gap: 0.75rem;
        list-style: none;
    }
`)

class ContactPage extends HTMLElement {
    constructor() {
        super()

        const shadow = this.attachShadow({ mode: 'open' })

        shadow.adoptedStyleSheets = [baseStyles, pageStyles, sheet]
        shadow.innerHTML = `
            <main class="page section">
                <h1>Contact</h1>
                <p class="text message-text" role="status"></p>
                <ul class="contacts" hidden></ul>
            </main>
        `

        this._message = shadow.querySelector('.message-text')
        this._contacts = shadow.querySelector('.contacts')
    }

    connectedCallback() {
        this._load()
    }

    async _load() {
        this._setMessage('Loading...')

        try {
            const contacts = await api.contacts.list()

            if (contacts.length === 0) {
                this._setMessage('No contacts yet')
                return
            }

            this._render(contacts)
        } catch (error) {
            console.error(error)
            this._setMessage('Failed to load contacts')
        }
    }

    _render(contacts) {
        const items = contacts.map(contact => {
            const li = document.createElement('li')
            const anchor = document.createElement('fc-link')

            anchor.to = contact.url
            anchor.textContent = contact.label
            anchor.dataset.type = contact.type

            li.append(anchor)
            return li
        })

        this._contacts.replaceChildren(...items)
        this._contacts.hidden = false
        this._message.hidden = true
    }

    _setMessage(message) {
        this._message.textContent = message
        this._message.hidden = false
        this._contacts.hidden = true
    }
}

customElements.define('fc-contact-page', ContactPage)
