 function renderCart() {
            const cart = getCart();
            const container = document.getElementById('cartContent');

            if (cart.length === 0) {
                container.innerHTML = `
                    <div class="empty">
                        <p style="font-size:3rem;margin:0">🛒</p>
                        <p>Ваша корзина пока пуста.</p>
                        <a href="/" class="btn">Перейти в каталог</a>
                    </div>`;
                return;
            }

            const total = cart.reduce((s, i) => s + i.price * i.quantity, 0);

            container.innerHTML = `
                <table>
                    <thead>
                        <tr>
                            <th>Товар</th>
                            <th>Цена</th>
                            <th>Количество</th>
                            <th>Сумма</th>
                            <th></th>
                        </tr>
                    </thead>
                    <tbody>
                        ${cart.map(i => `
                            <tr>
                                <td>
                                    <div style="display:flex;align-items:center;gap:0.7rem">
                                        <img src="${i.image_url || 'https:'}"
                                             style="width:60px;height:60px;object-fit:cover;border-radius:8px;background:#FFD6DC">
                                        <span>${i.name}</span>
                                    </div>
                                </td>
                                <td>${i.price.toFixed(2)} ₽</td>
                                <td>
                                    <button class="qty-btn" onclick="changeQty(${i.id}, -1)">−</button>
                                    <span class="qty-display">${i.quantity}</span>
                                    <button class="qty-btn" onclick="changeQty(${i.id}, 1)">+</button>
                                </td>
                                <td>${(i.price * i.quantity).toFixed(2)} ₽</td>
                                <td><button class="qty-btn" title="Удалить" onclick="removeItem(${i.id})">✕</button></td>
                            </tr>
                        `).join('')}
                    </tbody>
                    <tfoot>
                        <tr>
                            <td colspan="3">Итого:</td>
                            <td colspan="2">${total.toFixed(2)} ₽</td>
                        </tr>
                    </tfoot>
                </table>

                <h2 style="margin-top:2rem">Оформление заказа</h2>
                <form class="grid" id="orderForm">
                    <label>Ваше имя
                        <input name="customer_name" required>
                    </label>
                    <label>Телефон
                        <input name="phone" required placeholder="+7 ...">
                    </label>
                    <label>Email
                        <input name="email" type="email">
                    </label>
                    <label>Адрес доставки
                        <textarea name="address" rows="2" placeholder="Город, улица, дом, квартира"></textarea>
                    </label>
                    <button class="btn" type="submit">Оформить заказ на ${total.toFixed(2)} ₽</button>
                </form>
            `;

            document.getElementById('orderForm').addEventListener('submit', submitOrder);
        }

        function changeQty(id, delta) {
            const cart = getCart();
            const item = cart.find(i => i.id === id);
            if (!item) return;
            item.quantity += delta;
            if (item.quantity > item.stock) { item.quantity = item.stock; alert('Больше нет на складе'); }
            if (item.quantity <= 0) { removeItem(id); return; }
            saveCart(cart);
            renderCart();
        }

        function removeItem(id) {
            saveCart(getCart().filter(i => i.id !== id));
            renderCart();
        }

        async function submitOrder(e) {
            e.preventDefault();
            const form = e.target;
            const data = Object.fromEntries(new FormData(form));
            const cart = getCart();

            const payload = {
                customer_name: data.customer_name,
                phone: data.phone,
                email: data.email,
                address: data.address,
                items: cart.map(i => ({
                    toy_id: i.id, name: i.name,
                    price: i.price, quantity: i.quantity
                }))
            };

            try {
                const res = await fetch('/api/orders', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify(payload)
                });
                const result = await res.json();

                if (res.ok) {
                    localStorage.removeItem(CART_KEY);
                    updateCartBadge();
                    document.getElementById('cartContent').innerHTML = `
                        <div class="alert success">
                            <h2 style="margin-top:0">Заказ №${result.order_id} оформлен!</h2>
                            <p>Сумма: <b>${result.total.toFixed(2)} ₽</b></p>
                            <p>Мы свяжемся с вами в ближайшее время для подтверждения.</p>
                            <a href="/" class="btn">Вернуться в каталог</a>
                        </div>
                    `;
                } else {
                    alert('Ошибка: ' + (result.error || 'не удалось оформить заказ'));
                }
            } catch (err) {
                alert('Ошибка сети: ' + err.message);
            }
        }

        renderCart();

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