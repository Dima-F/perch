// Пошук у селектах: поверх select[data-search] будується combobox.
// Нативний select лишається в DOM (прихований) і тримає значення для форми.
(function () {
	"use strict";

	function norm(s) {
		return s.toLocaleLowerCase("uk").trim();
	}

	function enhanceSelect(select) {
		select.dataset.enhanced = "1";
		if (select.parentNode.classList.contains("select-search")) return;

		var wrap = document.createElement("div");
		wrap.className = "select-search";
		select.parentNode.insertBefore(wrap, select);
		wrap.appendChild(select);
		select.classList.add("select-search-native");
		// ховаємо інлайн, щоб не залежати від (можливо закешованого) CSS
		select.style.cssText =
			"position:absolute;width:1px;height:1px;padding:0;margin:0;border:0;" +
			"overflow:hidden;clip-path:inset(50%);white-space:nowrap;bottom:0;left:50%;opacity:0;pointer-events:none";
		select.tabIndex = -1;

		var listId = (select.id || select.name) + "-listbox";
		var input = document.createElement("input");
		input.type = "text";
		input.autocomplete = "off";
		input.setAttribute("role", "combobox");
		input.setAttribute("aria-autocomplete", "list");
		input.setAttribute("aria-expanded", "false");
		input.setAttribute("aria-controls", listId);

		var list = document.createElement("ul");
		list.id = listId;
		list.setAttribute("role", "listbox");
		list.hidden = true;

		wrap.insertBefore(input, select);
		wrap.appendChild(list);

		// label for="id" має фокусувати пошуковий input
		if (select.id) {
			input.id = select.id + "-search";
			var label = document.querySelector('label[for="' + select.id + '"]');
			if (label) label.htmlFor = input.id;
		}

		var empty = select.querySelector('option[value=""]');
		input.placeholder = empty ? empty.text : "Пошук…";

		var items = []; // видимі опції: {opt, li}
		var active = -1;

		function selectedText() {
			var opt = select.options[select.selectedIndex];
			return opt && opt.value !== "" ? opt.text : "";
		}

		function syncInput() {
			input.value = selectedText();
		}

		function setActive(i) {
			if (active >= 0 && items[active]) items[active].li.classList.remove("active");
			active = i;
			if (active >= 0 && items[active]) {
				var li = items[active].li;
				li.classList.add("active");
				li.scrollIntoView({ block: "nearest" });
			}
		}

		function render(query) {
			var q = norm(query);
			list.innerHTML = "";
			items = [];
			active = -1;
			Array.prototype.forEach.call(select.options, function (opt) {
				if (opt.disabled) return;
				if (q && opt.value !== "" && norm(opt.text).indexOf(q) === -1) return;
				var li = document.createElement("li");
				li.setAttribute("role", "option");
				li.textContent = opt.text;
				if (opt.value === "") li.classList.add("placeholder");
				if (opt.selected && opt.value !== "") li.setAttribute("aria-selected", "true");
				li.addEventListener("mousedown", function (e) {
					e.preventDefault(); // не втрачати фокус до вибору
					choose(opt);
				});
				list.appendChild(li);
				items.push({ opt: opt, li: li });
			});
			if (!items.length || (items.length === 1 && items[0].opt.value === "" && q)) {
				var none = document.createElement("li");
				none.className = "empty";
				none.textContent = "Нічого не знайдено";
				list.appendChild(none);
			}
			// активна — вибрана опція, або перший збіг при пошуку
			var idx = -1;
			for (var i = 0; i < items.length; i++) {
				if (q ? items[i].opt.value !== "" : items[i].opt.selected) { idx = i; break; }
			}
			setActive(idx);
		}

		function open() {
			if (!list.hidden) return;
			render("");
			list.hidden = false;
			input.setAttribute("aria-expanded", "true");
		}

		function close() {
			list.hidden = true;
			input.setAttribute("aria-expanded", "false");
		}

		function choose(opt) {
			var changed = select.value !== opt.value;
			select.value = opt.value;
			syncInput();
			close();
			if (changed) select.dispatchEvent(new Event("change", { bubbles: true }));
		}

		input.addEventListener("focus", function () {
			open();
			input.select();
		});
		input.addEventListener("click", open);
		input.addEventListener("input", function () {
			list.hidden = false;
			input.setAttribute("aria-expanded", "true");
			render(input.value);
		});
		input.addEventListener("blur", function () {
			close();
			syncInput();
		});
		input.addEventListener("keydown", function (e) {
			switch (e.key) {
				case "ArrowDown":
					e.preventDefault();
					if (list.hidden) { open(); return; }
					if (items.length) setActive(Math.min(active + 1, items.length - 1));
					break;
				case "ArrowUp":
					e.preventDefault();
					if (list.hidden) { open(); return; }
					if (items.length) setActive(Math.max(active - 1, 0));
					break;
				case "Enter":
					if (!list.hidden) {
						e.preventDefault();
						if (active >= 0 && items[active]) choose(items[active].opt);
					}
					break;
				case "Escape":
					if (!list.hidden) {
						e.preventDefault(); // не закривати dialog
						e.stopPropagation();
						close();
						syncInput();
					}
					break;
				case "Tab":
					close();
					break;
			}
		});

		// Браузерна валідація required: фокусуємо пошуковий input
		select.addEventListener("invalid", function () {
			input.focus();
		});
		// Зміна значення ззовні (напр. form.reset або скрипт)
		select.addEventListener("change", syncInput);
		var form = select.form;
		if (form) form.addEventListener("reset", function () { setTimeout(syncInput); });

		syncInput();
	}

	function enhance(root) {
		var scope = root && root.querySelectorAll ? root : document;
		if (scope.matches && scope.matches("select[data-search]:not([data-enhanced])")) {
			enhanceSelect(scope);
		}
		scope.querySelectorAll("select[data-search]:not([data-enhanced])").forEach(enhanceSelect);
	}

	if (window.htmx) {
		htmx.onLoad(enhance);
	} else {
		document.addEventListener("DOMContentLoaded", function () { enhance(document); });
	}
})();
