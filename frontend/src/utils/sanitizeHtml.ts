import DOMPurify from "dompurify";

// Allowlist matches the seeded config-type instructions: headings, lists,
// links, code and simple emphasis. Scripts, styles, forms and embeds are
// stripped even if they appear in the database.
const ALLOWED_TAGS = [
    "div", "p", "br",
    "h1", "h2", "h3", "h4", "h5", "h6",
    "strong", "em", "b", "i", "u",
    "ul", "ol", "li",
    "a", "code", "pre", "span", "blockquote",
];

const ALLOWED_ATTR = ["href", "target", "rel", "class", "title"];

const FORBID_TAGS = [
    "style", "script", "iframe", "object", "embed",
    "form", "input", "button", "link", "meta", "base",
];

let hookInstalled = false;

function installLinkHook() {
    if (hookInstalled) {
        return;
    }

    hookInstalled = true;

    DOMPurify.addHook("afterSanitizeAttributes", (node) => {
        if (node.tagName === "A" && node.getAttribute("target") === "_blank") {
            node.setAttribute("rel", "noopener noreferrer");
        }
    });
}

export function sanitizeHtml(value?: string | null): string {
    if (!value) {
        return "";
    }

    installLinkHook();

    return DOMPurify.sanitize(value, {
        ALLOWED_TAGS,
        ALLOWED_ATTR,
        FORBID_TAGS,
        FORBID_ATTR: ["style"],
        ALLOWED_URI_REGEXP: /^(?:(?:https?|mailto):|\/|#)/i,
    });
}
