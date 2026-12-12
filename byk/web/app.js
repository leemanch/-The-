"use strict";
const app = document.querySelector("#app"),
  errorBox = document.querySelector("#error"),
  avatar = document.querySelector("#avatar");
let user,
  generation = 0;
const esc = (s) =>
  String(s).replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );
const date = (ts) =>
  new Intl.DateTimeFormat("ru-RU", {
    timeZone: "Europe/Moscow",
    dateStyle: "long",
  }).format(ts * 1000);
const reviewDate = new Intl.DateTimeFormat("ru-RU", {
  timeZone: "Europe/Moscow", day: "2-digit", month: "2-digit", year: "numeric",
});
const back = '<a class="back" href="#home">На главную</a>';
const publicLink = '<a class="foot" href="#public">Публичные оценки</a>';
async function api(path, body) {
  const response = await fetch(
    "/api/" + path,
    body === undefined
      ? {}
      : {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
        },
  );
  const result = await response.json();
  if (!response.ok) throw Error(result.error || "Запрос не выполнен");
  return result;
}
function report(e) {
  errorBox.textContent = e.message || "Ошибка соединения";
  errorBox.scrollIntoView({ block: "nearest" });
}
function onForm(fn) {
  const f = app.querySelector("form");
  f.onsubmit = async (e) => {
    e.preventDefault();
    const b = f.querySelector("button[type=submit]");
    if (b.disabled) return;
    b.disabled = true;
    errorBox.textContent = "";
    try {
      await fn(Object.fromEntries(new FormData(f)));
    } catch (e) {
      report(e);
    } finally {
      b.disabled = false;
    }
  };
}
function go(page) {
  if (location.hash === "#" + page) render();
  else location.hash = page;
}
function loginField(existing) {
  const hint = existing
    ? "Если вы ещё не выбирали логин, введите фамилию и имя через пробел."
    : "До 50 символов. Буквы, цифры, точка, дефис или подчёркивание.";
  return `<label>Логин<input name="Login" required autocomplete="username" autocapitalize="none" spellcheck="false" aria-describedby="login-hint"></label>
    <small id="login-hint">${hint}</small>`;
}
function auth(login) {
  const title = login ? "Вход" : "Регистрация";
  const names = login ? "" : `<label>Фамилия<input name="Last" autocomplete="family-name" required></label>
    <label>Имя<input name="First" autocomplete="given-name" required></label>`;
  app.innerHTML = `<nav class="tabs" aria-label="Аккаунт"><a href="#register" class="${login ? "" : "active"}">Регистрация</a><a href="#login" class="${login ? "active" : ""}">Вход</a></nav>
    <h1>${title}</h1><form class="form">${names}${loginField(login)}
    <label>Пароль<input name="Password" type="password" required autocomplete="${login ? "current-password" : "new-password"}"></label>
    ${login ? "" : "<small>От 3 до 30 символов</small>"}
    <button type="submit" class="primary">${login ? "Войти" : "Создать аккаунт"}</button></form>${publicLink}`;
  onForm(async (data) => {
    await api(login ? "login" : "register", data);
    go("home");
  });
}
function home() {
  app.innerHTML =
    `<div class="home">
      <a class="btn primary" href="#add"><span aria-hidden="true" class="symbol">+</span>Добавить блюдо</a>
      <a class="btn" href="#rate"><span aria-hidden="true" class="symbol">☆</span>Оценить блюдо</a>
      <a class="btn" href="#public"><span aria-hidden="true" class="symbol">≡</span>Публичные оценки</a>
      ${user.admin ? '<a class="btn" href="#admin"><span aria-hidden="true" class="symbol">⚙</span>Админ-панель</a>' : ''}
    </div>`;
}
const commentField = `<label>Комментарий <small>· по желанию</small>
  <textarea name="Comment" rows="3" aria-describedby="comment-limit"></textarea>
  <small id="comment-limit"></small></label>`;

function setupComment() {
  const field = app.querySelector('textarea[name="Comment"]');
  const hint = app.querySelector("#comment-limit");
  function compact(text) {
    return text.replace(/[\r\u0085\u2028\u2029]/g, "\n")
      .replace(/[^\S\n]+/g, " ").replace(/ *\n[ \n]*/g, "\n").trimStart();
  }
  function update() {
    const raw = field.value;
    const text = compact(raw);
    if (text !== raw) {
      const cursor = compact(raw.slice(0, field.selectionStart)).length;
      field.value = text;
      field.setSelectionRange(cursor, cursor);
    }
    const trimmed = text.trimEnd();
    const length = Array.from(trimmed).length;
    const lines = trimmed.split("\n").length;
    const error = length > 100 || lines > 3 ? "Сократите комментарий до 100 символов и 3 строк." : "";
    field.setCustomValidity(error);
    field.setAttribute("aria-invalid", String(Boolean(error)));
    hint.textContent = error || `${length}/100 символов · до 3 строк`;
  }
  field.addEventListener("input", event => { if (!event.isComposing) update(); });
  field.addEventListener("compositionend", update);
  update();
}

function commentHTML(text) {
  if (!text) return "";
  const chars = Array.from(text);
  const preview = chars.length > 100 ? chars.slice(0, 99).join("") + "…" : text;
  return `<p class="muted review-comment">${esc(preview)}</p>`;
}

function add(favorite = false) {
  app.innerHTML =
    back +
    `<h1>Добавить блюдо</h1><form class="form"><label>Поиск по каталогу<input id="query" autocomplete="off" placeholder="Начните вводить название"></label><div id="choices" class="list" aria-label="Подсказки"></div><button type="button" id="other">Другое</button><label id="custom" hidden>Название блюда<input name="Name" placeholder="От 1 до 50 символов"></label><button type="submit" class="primary">Добавить в список</button></form><h2>Текущий визит · ${user.queue.length}</h2><div id="queue"></div><a class="foot" href="#rate">Перейти к оценке</a>`;
  const q = app.querySelector("#query"),
    choices = app.querySelector("#choices"),
    custom = app.querySelector("#custom"),
    field = custom.querySelector("input");
  if (favorite) {
    app.querySelector(".back").outerHTML = '<a class="back" href="#personal">В профиль</a>';
    app.querySelector("h1").textContent = "Любимое блюдо";
    app.querySelector("#other").hidden = true;
    app.querySelector("h2").remove();
    app.querySelector("#queue").remove();
    app.querySelector(".foot").remove();
    const submit = app.querySelector("[type=submit]");
    submit.insertAdjacentHTML("beforebegin", commentField);
    setupComment();
    submit.textContent = "Сохранить в любимых";
  }
  if (!favorite) {
    app.querySelector("[type=submit]").insertAdjacentHTML("beforebegin",
      '<label hidden id="portion-label">Порция<select id="portion"></select></label><label>Цена, ₽ <small id="price-hint">· по желанию</small><input name="Price" inputmode="decimal" placeholder="Например, 450,50"></label>');
  }
  const price = app.querySelector('[name="Price"]');
  const portion = app.querySelector("#portion");
  function showPrices(options = []) {
    if (!price) return;
    portion.replaceChildren();
    portion.parentElement.hidden = options.length < 2;
    price.value = "";
    const hint = app.querySelector("#price-hint");
    hint.textContent = "· по желанию";
    if (!options.length) return;
    if (options.length > 1) portion.add(new Option("Выберите порцию", ""));
    for (const option of options) {
      portion.add(new Option([option.portion, rubles.format(option.kopecks / 100)].filter(Boolean).join(" · "), option.kopecks));
    }
    const update = () => {
      price.value = portion.value === "" ? "" : String(Number(portion.value) / 100).replace(".", ",");
      hint.textContent = options.length === 1 && options[0].portion ? "· по меню, " + options[0].portion : "· по меню";
    };
    portion.onchange = update;
    update();
  }
  let chosen = "",
    other = false,
    seq = 0;
  async function search() {
    const n = ++seq;
    chosen = "";
    other = false;
    showPrices();
    custom.hidden = true;
    field.required = false;
    choices.replaceChildren();
    const names = await api("catalog?prices=1&q=" + encodeURIComponent(q.value));
    if (n !== seq) return;
    if (!names.length)
      choices.textContent = favorite ? "Совпадений нет." : "Совпадений нет. Можно выбрать «Другое».";
    for (const {Name: name, Prices: options} of names) {
      const b = document.createElement("button");
      b.type = "button";
      b.textContent = name;
      b.onclick = () => {
        seq++;
        chosen = name;
        q.value = name;
        choices.replaceChildren();
        showPrices(options || []);
        (portion && !portion.parentElement.hidden ? portion : app.querySelector("[type=submit]")).focus();
      };
      choices.append(b);
    }
  }
  q.oninput = () => search().catch(report);
  q.onfocus = () => {
    if (!chosen) search().catch(report);
  };
  app.querySelector("#other").onclick = () => {
    seq++;
    other = true;
    showPrices();
    chosen = "";
    field.value = q.value;
    choices.replaceChildren();
    q.value = "";
    custom.hidden = false;
    field.required = true;
    field.focus();
  };
  onForm(async (data) => {
    if (favorite) {
      if (!chosen) throw Error("Выберите блюдо из подсказок");
      await api("favorite", {Name:chosen, Comment:data.Comment});
      go("personal");
      return;
    }
    if (!other && !chosen) throw Error("Выберите подсказку или «Другое»");
    const raw = data.Price.trim();
    if (!portion.parentElement.hidden && !portion.value && !raw) throw Error("Выберите порцию или укажите цену по чеку.");
    if (raw && !/^\d{1,6}([.,]\d{1,2})?$/.test(raw)) throw Error("Введите цену от 0 до 999 999,99 ₽, до двух знаков после запятой.");
    const PriceKopecks = raw ? Math.round(Number(raw.replace(",", ".")) * 100) : null;
    await api("add", { Name: other ? data.Name : chosen, Other: other, PriceKopecks });
    await render();
    app.querySelector("#query")?.focus();
  });
  if (favorite) return;
  const queue = app.querySelector("#queue");
  if (!user.queue.length) queue.textContent = "Список пока пуст.";
  user.queue.forEach((d) => {
    const row = document.createElement("div");
    row.className = "row";
    row.innerHTML = `<span>${esc(d.Name)} ${priceLabel(d)}</span><button class="quiet" aria-label="Убрать ${esc(d.Name)}">Убрать</button>`;
    row.querySelector("button").onclick = async () => {
      try {
        await api("remove", { ID: d.ID });
        await render();
      } catch (e) {
        report(e);
      }
    };
    queue.append(row);
  });
}
const rubles = new Intl.NumberFormat("ru-RU", {style:"currency",currency:"RUB",minimumFractionDigits:0});
function priceLabel(dish) {
  return dish.PriceKopecks == null ? "" : `<small>${rubles.format(dish.PriceKopecks / 100)}</small>`;
}
function scale(name, title) {
  return `<fieldset class="score"><legend>${title}</legend><div class="scale">${Array.from({ length: 10 }, (_, i) => `<label><input type="radio" name="${name}" value="${i + 1}" required>${i + 1}</label>`).join("")}</div></fieldset>`;
}
function rate(existing, admin = false) {
  const d = existing || user.queue[0];
  if (!d) {
    app.innerHTML =
      back +
      '<h1>Список пуст</h1><p>Добавьте блюда текущего визита, чтобы оценить их по очереди.</p><a class="btn primary" href="#add">Добавить блюдо</a>';
    return;
  }
  app.innerHTML =
    (existing ? '<button class="quiet" id="cancel-edit">Отмена</button><p class="muted">Изменение оценки</p>' : back + `<p class="muted">Осталось оценить · ${user.queue.length}</p>`) +
    `<h1>${esc(d.Name)}</h1>${priceLabel(d)}<form class="form">${scale("Taste", "Вкус")}${scale("Looks", "Внешний вид")}${commentField}<small>Оценки и комментарий будут видны всем под вашим именем.</small><button class="primary" type="submit">${existing ? "Сохранить изменения" : user.queue.length === 1 ? "Завершить" : "Продолжить"}</button></form>`;
  if (existing) {
    const fields = app.querySelector("form").elements;
    fields.Taste.value = existing.Taste;
    fields.Looks.value = existing.Looks;
    fields.Comment.value = existing.Comment;
    if (admin) {
      fields.Comment.closest("label").insertAdjacentHTML("beforebegin", '<label>Дата оценки<input type="date" name="Day" required></label>');
      fields.Day.value = reviewDate.format(existing.Date * 1000).split(".").reverse().join("-");
    }
    app.querySelector("#cancel-edit").onclick = render;
    app.focus();
    window.scrollTo(0, 0);
  }
  setupComment();
  onForm(async (v) => {
    await api(admin ? "admin/edit" : existing ? "reviews/edit" : "rate", {
      ID: d.ID,
      Taste: +v.Taste,
      Looks: +v.Looks,
      Comment: v.Comment,
      Day: v.Day,
    });
    if (existing) await render();
    else if (user.queue.length === 1) go("profile");
    else await render();
  });
}
function reviewHTML(r, heading = "h3") {
  return `<article class="review"><${heading}>${esc(r.Name)}</${heading}>${priceLabel(r)}<p class="metrics"><span>Вкус <b>${r.Taste}/10</b></span><span>Внешний вид <b>${r.Looks}/10</b></span></p>${commentHTML(r.Comment)}</article>`;
}
async function feed(mine, g, admin = false) {
  const [section, query] = location.hash.slice(1).split("?");
  const filters = new URLSearchParams(query);
  const personalTotals = mine ? await api("personal-day-totals") : {};
  const authors = mine ? [] : await api("authors");
  if (g !== generation) return;
  app.innerHTML =
    (user ? back : '<a class="back" href="#login">Войти</a>') +
    (mine
      ? `<h1>${esc(user.first)} ${esc(user.last)}</h1><p>Аккаунт создан ${date(user.created)}</p>
        <p class="profile-login">Логин · ${esc(user.login)}</p>
        ${user.login.includes(" ") ? '<a class="btn" href="#set-login">Выбрать логин</a>' : ""}
        ${publicLink}<h2>Мои оценки</h2>`
      : admin ? "<h1>Управление оценками</h1>" : "<h1>Публичные оценки</h1>") +
    (admin ? '<a class="btn" href="#admin">В админ-панель</a>' : '') +
    (mine ? '<a class="btn" href="#personal">Любимые блюда</a> <a class="btn" href="#notes">Заметки</a>' + (user.admin ? ' <a class="btn" href="#admin">Админ-панель</a>' : '') : '') +
    '<div class="filters">' + (mine ? '' : '<label>Автор<select id="author"><option value="">Все пользователи</option>' +
      authors.map(a => `<option value="${a.ID}">${esc(a.Name)}</option>`).join("") + '</select></label>') +
    '<label>Дата оценки<input type="date" id="day"></label><button id="reset-filters">Сбросить фильтры</button></div>' +
    '<div id="feed"></div><button hidden id="more">Показать ещё</button>';
  for (const key of ["author","day"]) {
    const field = app.querySelector("#" + key);
    if (!field) continue;
    field.value = filters.get(key) || "";
    field.onchange = () => {
      if (field.value) filters.set(key,field.value); else filters.delete(key);
      go(section + (filters.size ? "?" + filters : ""));
    };
  }
  app.querySelector("#reset-filters").onclick = () => go(section);
  const target = app.querySelector("#feed"),
    more = app.querySelector("#more");
  let before = "", currentGroup;
  const authorGroups = new Map();
  async function load() {
    if (more.disabled) return;
    more.disabled = true;
    try {
      do {
        await loadPage();
      } while (g === generation && !more.hidden && currentGroup?.open);
    } finally {
      more.disabled = false;
    }
  }
  async function loadPage() {
    const rows = await api(
      "reviews?mine=" +
        (mine ? "1" : "0") +
        "&before=" +
        encodeURIComponent(before) + "&day=" + encodeURIComponent(filters.get("day") || "") +
        "&author=" + encodeURIComponent(mine ? "" : filters.get("author") || ""),
    );
    if (g !== generation) return;
    if (!rows.length && !before) target.textContent = "Пока нет оценок.";
    for (const r of rows) {
      const day = reviewDate.format(r.Date * 1000);
      if (currentGroup?.dataset.day !== day) {
        authorGroups.clear();
        const group = document.createElement("details");
        group.open = Boolean(filters.get("day"));
        group.dataset.day = day;
        const summary = document.createElement("summary");
        summary.className = "date";
        summary.textContent = day;
        const total = personalTotals[day.split(".").reverse().join("-")];
        if (total) {
          const amount = document.createElement("small");
          amount.className = "profile-day-sum";
          amount.textContent = total.Kopecks == null ? "Нет цен" :
            (total.Missing ? "По известным ценам · " : "Итого · ") + rubles.format(total.Kopecks / 100);
          summary.append(amount);
        }
        group.append(summary);
        target.append(group);
        currentGroup = group;
        group.ontoggle = () => {
          if (group.open && group === currentGroup && !more.hidden && g === generation) {
            load().catch(report);
          }
        };
      }
      let container = currentGroup;
      if (!mine) {
        if (!authorGroups.has(r.AuthorID)) {
          const group = document.createElement("details");
          group.className = "author-group";
          group.open = Boolean(filters.get("author"));
          const summary = document.createElement("summary");
          summary.className = "date";
          summary.textContent = r.Author;
          group.append(summary);
          const total = document.createElement("p");
          total.setAttribute("role", "status");
          group.append(total);
          group.ontoggle = async () => {
            if (!group.open) return;
            total.textContent = "Считаем сумму…";
            try {
              const params = new URLSearchParams({author: r.AuthorID, day: day.split(".").reverse().join("-")});
              const sum = await api("day-total?" + params);
              const lines = [sum.Kopecks == null ? "За день · нет цен" :
                (sum.Missing ? "По известным ценам · " : "Итого за день · ") + rubles.format(sum.Kopecks / 100)];
              if (sum.Missing) lines.push("Без цены: " + sum.Missing);
              if (sum.Estimated) lines.push("С ценой из меню от 12.12.2026: " + sum.Estimated);
              total.textContent = lines.join(". ");
            } catch (e) { total.textContent = "Не удалось получить сумму. Откройте список ещё раз."; }
          };
          currentGroup.append(group);
          authorGroups.set(r.AuthorID, group);
        }
        container = authorGroups.get(r.AuthorID);
      }
      container.insertAdjacentHTML(
        "beforeend",
        reviewHTML(r),
      );
      if (mine || admin) {
        const controls = document.createElement("div");
        controls.className = "actions";
        controls.innerHTML = '<button type="button">Изменить</button><button type="button" class="quiet">Удалить</button>';
        container.lastElementChild.append(controls);
        controls.firstElementChild.onclick = () => rate(r, admin);
        controls.lastElementChild.onclick = async () => {
          if (!window.confirm(`Удалить оценку блюда «${r.Name}»?`)) return;
          try {
            await api(admin ? "admin/delete" : "reviews/delete", { ID: r.ID });
            await render();
          } catch (e) { report(e); }
        };
      }
      before = r.Date + "," + r.ID;
    }
    more.hidden = rows.length < 30;
  }
  more.onclick = () => load().catch(report);
  if (mine) {
    app.insertAdjacentHTML(
      "beforeend",
      '<div class="actions"><button id="logout">Выйти</button><a class="btn quiet" href="#delete">Удалить аккаунт</a></div>',
    );
    app.querySelector("#logout").onclick = async () => {
      try {
        await api("logout", {});
        go("login");
      } catch (e) {
        report(e);
      }
    };
  }
  await load();
}
async function personal(g) {
  const data = await api("personal");
  if (g !== generation) return;
  app.innerHTML = '<a class="back" href="#profile">В профиль</a><h1>Любимые блюда</h1><div id="favorites"></div>' +
    '<a class="btn" href="#favorite">Добавить любимое блюдо</a>';
  const list = app.querySelector("#favorites");
  if (!data.favorites.length) list.textContent = "Пока нет любимых блюд.";
  for (const item of data.favorites) {
    const card = document.createElement("article");
    card.className = "review";
    card.innerHTML = `<h3>${esc(item.Name)}</h3>${commentHTML(item.Comment)}<button>Убрать из любимых</button>`;
    card.querySelector("button").onclick = async () => {
      try { await api("favorite/remove",{ID:item.ID}); card.remove(); if (!list.children.length) list.textContent = "Пока нет любимых блюд."; }
      catch (e) { report(e); }
    };
    list.append(card);
  }
}
async function notes(g) {
  const items = await api("notes");
  if (g !== generation) return;
  app.innerHTML = '<a class="back" href="#profile">В профиль</a><h1>Заметки</h1>' +
    '<form class="form"><label>Текст заметки<textarea name="Comment" required rows="3"></textarea></label>' +
    '<button type="submit" class="primary">Добавить заметку</button><button type="button" hidden>Отмена</button></form><div id="notes-list"></div>';
  const form = app.querySelector("form");
  const submit = form.querySelector("[type=submit]");
  const cancel = form.querySelector("[type=button]");
  const list = app.querySelector("#notes-list");
  let editing = null;
  cancel.onclick = () => { editing = null; form.reset(); submit.textContent = "Добавить заметку"; cancel.hidden = true; };
  if (!items.length) list.textContent = "Пока нет заметок.";
  for (const n of items) {
    const card = document.createElement("article");
    card.className = "review";
    card.innerHTML = `<p>${esc(n.Body)}</p><div class="actions"><button>Изменить</button><button class="quiet">Удалить</button></div>`;
    card.querySelector("button").onclick = () => {
      editing = n.ID; form.elements.Comment.value = n.Body; submit.textContent = "Сохранить изменения";
      cancel.hidden = false; form.elements.Comment.focus();
    };
    card.querySelector(".quiet").onclick = async () => {
      if (!confirm("Удалить эту заметку?")) return;
      try { await api("notes/delete",{ID:n.ID}); await render(); } catch(e) { report(e); }
    };
    list.append(card);
  }
  onForm(async v => {
    await api(editing === null ? "notes/create" : "notes/edit", {...v,ID:editing});
    await render();
  });
}
async function manageUsers(g, message = "") {
  const accounts = await api("admin/users");
  if (generation !== g) return;
  app.innerHTML = '<a class="back" href="#admin">В админ-панель</a><h1>Пользователи</h1><p role="status"></p>';
  app.querySelector("[role=status]").textContent = message;
  if (!accounts.length) {
    app.insertAdjacentHTML("beforeend", "<p>Пока нет пользователей.</p>");
    return;
  }
  app.insertAdjacentHTML("beforeend", `
    <div class="filters"><label>Пользователь<select id="account">
      <option value="">Выберите пользователя</option>
    </select></label></div>
    <form class="form" hidden>
      <label>Имя<input name="First" required></label>
      <label>Фамилия<input name="Last" required></label>
      <button class="primary" type="submit">Сохранить изменения</button>
      <button class="quiet" type="button">Удалить пользователя</button>
    </form>`);
  const select = app.querySelector("#account");
  const form = app.querySelector("form");
  for (const account of accounts) select.add(new Option(account.First + " " + account.Last + " · " + account.Login, account.ID));
  let selected;
  select.onchange = () => {
    selected = accounts.find(account => account.ID === Number(select.value));
    form.hidden = !selected;
    errorBox.textContent = "";
    if (selected) {
      form.elements.First.value = selected.First;
      form.elements.Last.value = selected.Last;
    }
  };
  onForm(async values => {
    await api("admin/users/rename", {ID:selected.ID, ...values});
    await manageUsers(g, "Имя и фамилия сохранены.");
  });
  form.querySelector(".quiet").onclick = async () => {
    if (!confirm(`Удалить пользователя ${selected.First} ${selected.Last}? Его оценки, список блюд, любимые блюда и заметка будут удалены. Все сеансы входа завершатся.`)) return;
    try {
      await api("admin/users/delete", {ID:selected.ID});
      await manageUsers(g, "Пользователь удалён.");
    } catch (e) { report(e); }
  };
}
async function render() {
  const g = ++generation;
  errorBox.textContent = "";
  try {
    const state = await api("state");
    if (g !== generation) return;
    user = state;
    avatar.hidden = !user;
    avatar.textContent = user
      ? (Array.from(user.first)[0] + Array.from(user.last)[0]).toLocaleUpperCase("ru")
      : "";
    const page = location.hash.slice(1).split("?")[0];
    if (page === "public") await publicVisits(g);
    else if (!user) auth(page === "login");
    else if (page === "profile") await feed(true, g);
    else if (page === "set-login" && user.login.includes(" ")) {
      app.innerHTML = `<a class="back" href="#profile">В профиль</a><h1>Выбрать логин</h1>
        <form class="form">${loginField(false)}
        <small>Логин можно выбрать один раз. В следующий раз введите его и свой прежний пароль.</small>
        <button type="submit" class="primary">Сохранить логин</button></form>`;
      onForm(async data => {
        await api("set-login", data);
        go("profile");
      });
    }
    else if (page === "admin" && user.admin) {
      app.innerHTML = back + '<h1>Админ-панель</h1><nav class="form" aria-label="Администрирование"><a class="btn" href="#admin-users">Пользователи</a><a class="btn" href="#admin-reviews">Оценки</a></nav>';
    }
    else if (page === "admin-reviews" && user.admin) await feed(false, g, true);
    else if (page === "admin-users" && user.admin) await manageUsers(g);
    else if (page === "personal") await personal(g);
    else if (page === "notes") await notes(g);
    else if (page === "favorite") add(true);
    else if (page === "add") add();
    else if (page === "rate") rate();
    else if (page === "delete") {
      app.innerHTML =
        '<a class="back" href="#profile">В профиль</a><h1>Удалить аккаунт?</h1><p>Все ваши оценки и блюда текущего визита будут удалены без возможности восстановления.</p><form class="form"><label>Подтвердите пароль<input name="Password" type="password" required autocomplete="current-password"></label><button type="submit">Удалить навсегда</button></form>';
      onForm(async (v) => {
        await api("delete", v);
        go("register");
      });
    } else home();
    if (g === generation) {
      app.focus();
      window.scrollTo(0, 0);
    }
  } catch (e) {
    if (g === generation) report(e);
  }
}
window.addEventListener("hashchange", render);
render();
