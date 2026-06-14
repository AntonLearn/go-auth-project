// Package handler реализует транспортный слой (HTTP) приложения.
// Данный файл расширяет пакет handler и содержит скомпилированные в рантайме
// HTML-шаблоны страниц авторизации и успешного входа в систему.
package handler

import "html/template"

// signInTemplate — Шаблон страницы входа (GET /api/signin)
var signInTemplate = template.Must(template.New("signin").Parse(`
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Авторизация | Go Auth</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; font-family: 'Segoe UI', system-ui, sans-serif; }
        body { background: #121214; color: #e1e1e6; display: flex; justify-content: center; align-items: center; height: 100vh; }
        .card { background: #202024; padding: 40px; border-radius: 8px; width: 100%; max-width: 400px; box-shadow: 0 8px 24px rgba(0,0,0,0.5); border: 1px solid #323238; position: relative; }
        h1 { margin-bottom: 24px; font-size: 24px; text-align: center; color: #00b37e; }
        .input-group { margin-bottom: 20px; }
        label { display: block; margin-bottom: 8px; font-size: 14px; color: #a8a8b3; }
        input { width: 100%; padding: 14px; background: #121214; border: 1px solid #323238; border-radius: 4px; color: #fff; font-size: 16px; outline: none; transition: border-color 0.2s; }
        input:focus { border-color: #00b37e; }
        button { width: 100%; padding: 14px; background: #00b37e; border: none; border-radius: 4px; color: #fff; font-size: 16px; font-weight: bold; cursor: pointer; transition: background 0.2s; margin-top: 10px; }
        button:hover { background: #008f64; }
        .footer { margin-top: 24px; text-align: center; font-size: 14px; color: #8d8d99; }
        .footer a { color: #00b37e; text-decoration: none; font-weight: 500; cursor: pointer; }
        .footer a:hover { text-decoration: underline; }
        .error-banner { background: #f75a68; color: #fff; padding: 12px; border-radius: 4px; margin-bottom: 20px; display: flex; align-items: center; gap: 8px; font-size: 14px; }
        
        /* Стили для информера автоматической регистрации */
        .info-bubble { display: none; background: #29292e; border: 1px solid #00b37e; color: #e1e1e6; padding: 16px; border-radius: 6px; margin-top: 16px; font-size: 13px; line-height: 1.5; text-align: left; box-shadow: 0 4px 12px rgba(0,0,0,0.3); animation: fadeIn 0.3s ease-in-out; }
        .info-bubble strong { color: #00b37e; }
        @keyframes fadeIn { from { opacity: 0; transform: translateY(-5px); } to { opacity: 1; transform: translateY(0); } }
    </style>
</head>
<body>
    <div class="card">
        <h1>Войти в систему</h1>
        
        {{ if .Error }}
        <div class="error-banner">
            <svg width="20" height="20" fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clip-rule="evenodd"></path></svg>
            <span>{{ .Error }}</span>
        </div>
        {{ end }}

        <form action="/api/signin" method="POST">
            <div class="input-group">
                <label for="email">E-mail</label>
                <input type="text" id="email" name="email" placeholder="admin@mail.com" autocomplete="off" required>
            </div>
            <div class="input-group">
                <label for="password">Пароль</label>
                <input type="text" id="password" name="password" placeholder="••••••••" autocomplete="off" required>
            </div>
            <button type="submit">Продолжить</button>
        </form>
        
        <div class="footer">
            Ещё нет аккаунта? <a id="show-info-btn">Создать профиль</a>
            
            <div id="info-bubble" class="info-bubble">
                У нас работает <strong>бесшовная регистрация</strong>! Специально создавать профиль не нужно. Просто введите ваш рабочий E-mail и желаемый пароль в форму выше и нажмите «Продолжить» — система автоматически зарегистрирует вас и создаст аккаунт.
            </div>
        </div>
    </div>

    <script>
        // Небольшой интерактив для раскрытия информера без перезагрузки страницы
        document.getElementById('show-info-btn').addEventListener('click', function(e) {
            e.preventDefault();
            const bubble = document.getElementById('info-bubble');
            if (bubble.style.display === 'block') {
                bubble.style.display = 'none';
            } else {
                bubble.style.display = 'block';
            }
        });

        const emailInput = document.getElementById('email');
        const passwordInput = document.getElementById('password');

        // Как только пользователь кликает на пароль, превращаем поле в настоящий password
        if (passwordInput) {
            passwordInput.addEventListener('focus', () => {
                passwordInput.type = 'password';
            });
        }

        // Если пришли после удаления, жестко вычищаем значения
        window.addEventListener('DOMContentLoaded', () => {
            const urlParams = new URLSearchParams(window.location.search);
            if (urlParams.get('deleted') === 'true') {
                // Трём фронтенд куки
                document.cookie.split(";").forEach(function(c) { 
                    document.cookie = c.replace(/^ +/, "").replace(/=.*/, "=;expires=" + new Date().toUTCString() + ";path=/"); 
                });

                if (emailInput) emailInput.value = '';
                if (passwordInput) {
                    passwordInput.type = 'text';
                    passwordInput.value = '';
                }
            }
        });
    </script>
</body>
</html>
`))

// successTemplate — Шаблон страницы успеха (POST /api/signin при верном пароле)
var successTemplate = template.Must(template.New("success").Parse(`
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Успешный вход</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; font-family: 'Segoe UI', system-ui, sans-serif; }
        body { background: #121214; color: #fff; display: flex; justify-content: center; align-items: center; height: 100vh; }
        .card { background: #202024; padding: 40px; border-radius: 8px; text-align: center; border: 1px solid #00b37e; box-shadow: 0 0 20px rgba(0,179,126,0.2); max-width: 400px; width: 100%; }
        h1 { color: #00b37e; margin-bottom: 15px; font-size: 24px; }
        p { color: #a8a8b3; margin-bottom: 25px; font-size: 16px; line-height: 1.5; }
        strong { color: #fff; }
        .btn-back { display: block; padding: 12px; background: #29292e; color: #e1e1e6; text-decoration: none; border-radius: 4px; font-weight: bold; font-size: 14px; border: 1px solid #323238; transition: background 0.2s; }
        .btn-back:hover { background: #323238; color: #fff; }
        
        /* Стили для кнопки деструктивного удаления аккаунта */
        .btn-delete { display: block; width: 100%; padding: 12px; background: #f75a68; color: #fff; border: none; border-radius: 4px; font-weight: bold; font-size: 14px; cursor: pointer; transition: background 0.2s; margin-top: 16px; }
        .btn-delete:hover { background: #c53b47; }
    </style>
</head>
<body>
    <div class="card">
        <h1>Вход выполнен! ✓</h1>
        <p>Добро пожаловать в систему, <strong>{{ .Email }}</strong>.<br>Токен авторизации успешно сохранен в Cookie-файлах вашего браузера.</p>
        
        <a href="/api/signin" class="btn-back">← Выйти / Вернуться назад</a>

        <button id="delete-account-btn" class="btn-delete">❌ Удалить мой аккаунт</button>
    </div>

    <script>
        document.getElementById('delete-account-btn').addEventListener('click', async function(e) {
            e.preventDefault();
            
            if (!confirm('Вы уверены, что хотите полностью и безвозвратно удалить свой профиль?')) {
                return;
            }

            try {
                const response = await fetch('/api/user/delete', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    }
                });

                const data = await response.json();

                if (response.ok && data.status === 'success') {
                    alert('Успешно: ' + (data.message || 'Ваш профиль был удален.'));
                    window.location.href = '/api/signin?deleted=true';
                } else {
                    alert('Ошибка выполнения: ' + (data.message || 'Не удалось удалить аккаунт.'));
                }
            } catch (error) {
                console.error('Ошибка сети:', error);
                alert('Произошла сетевая ошибка при попытке удалить аккаунт.');
            }
        });
    </script>
</body>
</html>
`))
