const CART_KEY = 'toy_cart_v1';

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
        if (existing.quantity < toy.stock) existing.quantity++;
        else { alert('Больше нет на складе'); return; }
    } else {
        if (toy.stock <= 0) { alert('Товара нет в наличии'); return; }
        cart.push({
            id: toy.ID, name: toy.name, price: toy.price,
            image_url: toy.image_url, stock: toy.stock, quantity: 1
        });
    }
    saveCart(cart);
    const badge = document.getElementById('cartCount');
    if (badge) { badge.style.transform = 'scale(1.4)'; setTimeout(() => badge.style.transform = '', 200); }
}
function updateCartBadge() {
    const badge = document.getElementById('cartCount');
    if (!badge) return;
    const count = getCart().reduce((s, i) => s + i.quantity, 0);
    badge.textContent = count;
}

document.addEventListener('DOMContentLoaded', updateCartBadge);