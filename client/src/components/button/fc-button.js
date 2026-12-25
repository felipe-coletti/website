import { buttonStyles } from './fc-button.styles.js'

class Button extends HTMLElement {
    static get observedAttributes() {
        return ['variant', 'text', 'disabled', 'icon-only']
    }

    constructor() {
        super()
    
        const shadow = this.attachShadow({ mode: 'open' })
    
        shadow.adoptedStyleSheets = [buttonStyles]
        shadow.innerHTML = `<button id="button"><slot id="label"></slot></button>`
    
        this._button = shadow.getElementById('button')
        this._label = shadow.getElementById('label')
        this._handleClick = this._handleClick.bind(this)
    }

    connectedCallback() {
        this.addEventListener('click', this._handleClick, true)

        this._updateContent()
        this._updateClasses()
    }

    disconnectedCallback() {
        this.removeEventListener('click', this._handleClick, true)
    }

    get variant() { return this.getAttribute('variant') || 'filled' }
    set variant(value) { this.setAttribute('variant', value) }

    get disabled() { return this.hasAttribute('disabled') }
    set disabled(value) {
        if (value) this.setAttribute('disabled', '')
        else this.removeAttribute('disabled')
    }

    attributeChangedCallback(name, oldValue, newValue) {
        if (oldValue === newValue) return

        if (name === 'text') {
            this._updateContent()
        } else if (['variant', 'disabled', 'icon-only'].includes(name)) {
            this._updateClasses()
        }
    }

    _handleClick(event) {
        if (this.hasAttribute('disabled')) {
            event.preventDefault()
            event.stopImmediatePropagation()
        }
    }

    _updateContent() {
        this._label.textContent = this.getAttribute('text') || 'Action'
    }

    _updateClasses() {
        this._button.classList.remove('filled', 'outline', 'ghost', 'icon-only', 'disabled')

        const variant = this.getAttribute('variant') || 'filled'
        
        if (['filled', 'outline', 'ghost'].includes(variant)) {
            this._button.classList.add(variant)
        } else {
            this._button.classList.add('filled')
        }

        if (this.hasAttribute('icon-only')) {
            this._button.classList.add('icon-only')
        }

        if (this.hasAttribute('disabled')) {
            this._button.classList.add('disabled')
            this._button.setAttribute('disabled', '')
        } else {
            this._button.removeAttribute('disabled')
        }
    }
}

customElements.define('fc-button', Button)
