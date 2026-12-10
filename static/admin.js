 window.addEventListener('load', () => {
            const preloader = document.getElementById('preloader');
            if (preloader) {
                preloader.classList.add('hidden');
                setTimeout(() => preloader.remove(), 800);
            }
        });
        async function loadAdminToys() {
            try {
                const res = await fetch('/api/toys');
                if (!res.ok) throw new Error('Ошибка сервера');
                
                const toys = await res.json();
                const tbody = document.getElementById('toysTableBody');
                
                if (!toys || toys.length === 0) {
                    tbody.innerHTML = '<tr><td colspan="5" style="text-align:center; color:#888;">Нет добавленных игрушек</td></tr>';
                    return;
                }

                tbody.innerHTML = toys.map(toy => `
                    <tr>
                        <td>${toy.ID}</td>
                        <td>${toy.name}</td>
                        <td>${toy.price.toFixed(2)} ₽</td>
                        <td>${toy.stock} шт.</td>
                        <td>
                            <button class="btn-delete" onclick="deleteToy(${toy.ID})">Удалить</button>
                        </td>
                    </tr>
                `).join('');
            } catch (err) {
                console.error(err);
                if (typeof showToast === 'function') {
                    showToast('Ошибка загрузки данных', true);
                }
            }
        }

        document.getElementById('createForm')?.addEventListener('submit', async (e) => {
            e.preventDefault();
            const form = e.target;
            const btn = form.querySelector('button');
            const data = Object.fromEntries(new FormData(form));
            
            data.price = parseFloat(data.price);
            data.stock = parseInt(data.stock) || 0;

            btn.textContent = 'Добавление...';
            btn.disabled = true;

            try {
                const res = await fetch('/api/admin/toys', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                        'Authorization': 'Bearer admin-secret-token'
                    },
                    body: JSON.stringify(data)
                });
                
                if (res.ok) {
                    if (typeof showToast === 'function') showToast('Игрушка успешно добавлена');
                    else alert('Игрушка успешно добавлена');
                    form.reset();
                    loadAdminToys();
                } else {
                    const err = await res.json();
                    if (typeof showToast === 'function') showToast(err.error || 'Ошибка добавления', true);
                    else alert(err.error || 'Ошибка добавления');
                }
            } catch (err) {
                if (typeof showToast === 'function') showToast('Ошибка сети', true);
                else alert('Ошибка сети');
            } finally {
                btn.textContent = 'Добавить';
                btn.disabled = false;
            }
        });
        async function deleteToy(id) {
            if (!confirm('Вы уверены, что хотите удалить игрушку?')) return;
            
            try {
                const res = await fetch(`/api/admin/toys/${id}`, {
                    method: 'DELETE',
                    headers: {
                        'Authorization': 'Bearer admin-secret-token'
                    }
                });

                if (res.ok) {
                    if (typeof showToast === 'function') showToast('Игрушка удалена');
                    loadAdminToys();
                } else {
                    if (typeof showToast === 'function') showToast('Ошибка удаления', true);
                }
            } catch (err) {
                if (typeof showToast === 'function') showToast('Ошибка сети', true);
            }
        }

        document.addEventListener('DOMContentLoaded', loadAdminToys);