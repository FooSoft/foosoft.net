function showLightbox(url) {
    const lightbox = document.querySelector('#lightbox');
    if (lightbox) {
        while (lightbox.lastChild) {
            lightbox.removeChild(lightbox.lastChild);
        }

        const image = document.createElement('img');
        image.setAttribute('src', url);
        lightbox.appendChild(image);

        lightbox.classList.remove('hidden');
        lightbox.focus();
    }
}

function hideLightbox() {
    const lightbox = document.querySelector('#lightbox');
    if (lightbox) {
        lightbox.classList.add('hidden');
        lightbox.blur();
    }
}

function initLightbox() {
    for (const link of document.querySelectorAll('a[href$=".png"], a[href$=".jpg"], a[href$=".gif"]')) {
        link.addEventListener('click', function(event) {
            event.preventDefault();
            showLightbox(link.getAttribute('href'));
        });
    }

    const lightbox = document.querySelector('#lightbox');
    if (lightbox) {
        lightbox.addEventListener('click', function(event) {
            if (event.target === this) {
                event.preventDefault();
                hideLightbox();
            }
        });

        lightbox.addEventListener('keydown', function(event) {
            if (event.key === 'Escape') {
                event.preventDefault();
                hideLightbox();
            }
        });
    }
}

function hideBurger() {
    const burger = document.querySelector('#navbar-burger');
    if (burger) {
        burger.checked = false;
    }
}

function initBurger() {
    const section = document.querySelector('section');
    if (section) {
        section.addEventListener('click', function() {
            hideBurger();
        });
    }

    const plate = document.querySelector('#navbar-plate');
    if (plate) {
        plate.addEventListener('keydown', function(event) {
            if (event.key === 'Escape') {
                hideBurger();
            }
        });
    }
}

function initCopy() {
    if (!navigator.clipboard) {
        return;
    }

    const parseText = (node) => {
        if (node.nodeType === 3) {
            return node.nodeValue;
        }

        let text = '';
        for (const child of node.childNodes) {
            text += parseText(child);
        }

        return text;
    }

    document.querySelectorAll('pre').forEach((pre) => {
        const code = pre.querySelector('code');
        if (code) {
            const button = document.createElement('button');
            button.title = 'Copy code';
            button.innerText = 'content_copy';
            button.addEventListener('click', () => {
                navigator.clipboard.writeText(parseText(code).trim())
            });

            pre.appendChild(button);
        }
    });
}

initLightbox();
initBurger();
initCopy();
