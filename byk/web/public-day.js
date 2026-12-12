"use strict";

const shortVisitDate = new Intl.DateTimeFormat("ru", {day: "numeric", month: "short", timeZone: "UTC"});
const fullVisitDate = new Intl.DateTimeFormat("ru", {day: "numeric", month: "long", year: "numeric", timeZone: "UTC"});
const dishPlural = new Intl.PluralRules("ru");

function dishWord(count) {
  return ({one: "блюдо", few: "блюда"})[dishPlural.select(count)] || "блюд";
}

function participantCard(person) {
  const [first, ...others] = person.Dishes;
  const hasPrice = person.Missing < person.Dishes.length;
  const price = hasPrice ? rubles.format(person.TotalKopecks / 100) : "Нет цен";
  const note = [];
  if (person.Missing) note.push("Без цены: " + person.Missing);
  if (person.Estimated) note.push("По меню от 12.12.2026: " + person.Estimated);
  return `<section class="visit-card">
    <div class="visit-person"><h3>${esc(person.Name)}</h3><div class="visit-sum"><small>${person.Missing && hasPrice ? "По известным ценам" : "Итого"}</small><strong>${price}</strong></div></div>
    ${note.length ? `<small class="visit-price-note">${note.join(" · ")}</small>` : ""}
    ${reviewHTML(first, "h4")}
    ${others.length ? `<details class="visit-more"><summary class="date"><span>Ещё ${others.length} ${dishWord(others.length)}</span><span>Свернуть</span></summary>${others.map(d => reviewHTML(d, "h4")).join("")}</details>` : ""}
  </section>`;
}

async function publicVisits(g) {
  const filters = new URLSearchParams(location.hash.split("?")[1]);
  const data = await api("public-day?" + new URLSearchParams({day: filters.get("day") || ""}));
  if (g !== generation) return;
  const {recent, day, people} = data;
  const author = filters.get("author");
  function visitLink(chosenDay, chosenAuthor) {
    const params = new URLSearchParams();
    if (chosenDay) params.set("day", chosenDay);
    if (chosenAuthor) params.set("author", chosenAuthor);
    return "#public" + (params.size ? "?" + params : "");
  }
  const dates = recent.map(value => {
    const instant = new Date(value + "T12:00:00Z");
    return `<a class="visit-chip" href="${visitLink(value)}" aria-label="${fullVisitDate.format(instant)}"${value === day ? ' aria-current="date"' : ""}>${shortVisitDate.format(instant).replace(/\.$/, "")}</a>`;
  });
  const visible = author ? people.filter(p => String(p.ID) === author) : people;
  app.innerHTML = (user ? back : '<a class="back" href="#login">Войти</a>') +
    '<h1>Публичные оценки</h1>' +
    `<nav class="visit-days" aria-label="Даты посещений">${dates.join("")}<button class="visit-chip calendar-button" type="button"${day && !recent.includes(day) ? ' aria-current="date"' : ""}>Календарь</button></nav>
     <label class="calendar-field" hidden>Выбрать дату<input type="date" value="${day}"></label>` +
    (day ? `<h2 class="visit-heading">${fullVisitDate.format(new Date(day + "T12:00:00Z"))}</h2>` : "") +
    ((people.length || author) ? `<div class="filters visit-filter"><select aria-label="Участник"><option value="">Все участники</option>
      ${author && !visible.length ? '<option selected disabled>Участник без оценок за этот день</option>' : ""}
      ${people.map(p => `<option value="${p.ID}"${String(p.ID) === author ? " selected" : ""}>${esc(p.Name)}</option>`).join("")}</select></div>` : "") +
    (visible.length ? visible.map(participantCard).join("") :
      `<p class="muted">${!recent.length ? "Пока нет публичных оценок." : author ? "У выбранного участника за эту дату нет оценок." : "За эту дату оценок нет."}</p>`);
  const calendar = app.querySelector('input[type="date"]');
  app.querySelector(".calendar-button").onclick = () => {
    calendar.parentElement.hidden = false;
    calendar.focus();
    try { calendar.showPicker?.(); } catch { /* The visible date field also supports keyboard entry. */ }
  };
  calendar.onchange = () => { location.hash = visitLink(calendar.value); };
  const select = app.querySelector(".visit-filter select");
  if (select) select.onchange = () => { location.hash = visitLink(day, select.value); };
}
