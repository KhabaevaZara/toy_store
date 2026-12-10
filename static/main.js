// static/main.js
const CART_KEY = 'toy_cart_v1';

// --- Система уведомлений (Toast) ---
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

// --- Корзина (только глобальные функции) ---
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

// Инициализация бейджа корзины
document.addEventListener('DOMContentLoaded', updateCartBadge);