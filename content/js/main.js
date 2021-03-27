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

initLightbox();
