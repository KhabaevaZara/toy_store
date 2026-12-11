const CART_KEY = 'toy_cart_v1';
function showToast(message, isError = false) {
    let container = document.getElementById('toast-container');
    if (!container) {
        container = document.createElement('div');
        container.id = 'toast-container';
        document.body.appendChild(container);
    }

    const toast = document.createElement('div');
    toast.className = 'toast';
    if (isError) toast.style.borderLeftColor = '#d9534f';
    
    toast.innerHTML = `<span>${isError ? '⚠️' : '✨'}</span> <span>${message}</span>`;
    container.appendChild(toast);

    setTimeout(() => {
        toast.classList.add('hiding');
        toast.addEventListener('animationend', () => toast.remove());
    }, 3000);
}

function getCart() {
    try { return JSON.parse(localStorage.getItem(CART_KEY)) || []; }
    catch { return []; }
}

function saveCart(cart) {
    localStorage.setItem(CART_KEY, JSON.stringify(cart));
    updateCartBadge();
}

function addToCart(toy) {
    const cart = getCart();
    const existing = cart.find(i => i.id === toy.ID);
    
    if (existing) {
        if (existing.quantity < toy.stock) {
            existing.quantity++;
            showToast(`Количество "${toy.name}" увеличено`);
        } else {
            showToast('Больше нет на складе', true);
            return;
        }
    } else {
        if (toy.stock <= 0) {
            showToast('Товара нет в наличии', true);
            return;
        }
        cart.push({
            id: toy.ID, name: toy.name, price: toy.price,
            image_url: toy.image_url, stock: toy.stock, quantity: 1
        });
        showToast(`"${toy.name}" добавлен в корзину`);
    }
    saveCart(cart);
}

function updateCartBadge() {
    const badge = document.getElementById('cartCount');
    if (!badge) return;
    
    const count = getCart().reduce((s, i) => s + i.quantity, 0);
    
    if (badge.textContent !== count.toString()) {
        badge.textContent = count;
        badge.classList.add('badge-pulse');
        setTimeout(() => badge.classList.remove('badge-pulse'), 400);
    }
}

document.addEventListener('DOMContentLoaded', updateCartBadge);

        window.addEventListener('load', () => {
            const preloader = document.getElementById('preloader');
            preloader.classList.add('hidden');

            setTimeout(() => preloader.remove(), 1000);
        });

        async function loadToys() {
            const age = document.getElementById('ageFilter').value;
            const sort = document.getElementById('sortSelect').value;
            let url = '/api/toys?';
            if (age) url += `age=${encodeURIComponent(age)}&`;
            url += `sort=${sort}`;

            const res = await fetch(url);
            const toys = await res.json();
            const container = document.getElementById('toysContainer');

            if (!toys || toys.length === 0) {
                container.innerHTML = '<div class="empty">Игрушек пока нет.</div>';
                return;
            }

            container.innerHTML = toys.map(toy => `
                <div class="toy-card">
                    <div class="toy-image-container">
                        <img src="${toy.image_url || 'https:'}" alt="${toy.name}">
                    </div>
                    <div class="toy-info">
                        <h3>${toy.name}</h3>
                        <p class="toy-desc">${toy.description || 'Отличный подарок для вашего ребенка'}</p>
                        <div class="toy-meta">
                            <span>Возраст: ${toy.age_group || '0+'}</span>
                            <span>В наличии: ${toy.stock}</span>
                        </div>
                        <div class="price">${toy.price.toFixed(0)} ₽</div>
                        <button class="btn" onclick='addToCart(${JSON.stringify(toy)})'
                            ${toy.stock <= 0 ? 'disabled' : ''}>
                            ${toy.stock > 0 ? 'В корзину' : 'Нет в наличии'}
                        </button>
                    </div>
                </div>
            `).join('');
        }

        document.getElementById('ageFilter').addEventListener('change', loadToys);
        document.getElementById('sortSelect').addEventListener('change', loadToys);
        
        loadToys();