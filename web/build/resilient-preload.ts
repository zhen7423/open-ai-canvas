import type { Plugin } from "vite";

export function resilientPreload(): Plugin {
    return {
        name: "canvas-resilient-preload",
        apply: "build",
        enforce: "post",
        transform(code, id) {
            if (id !== "\0vite/preload-helper.js") return;
            // 这里比较的是打包器重新打印后交给 transform 的模块正文，不是 Vite dist 里的模板原文：
            // 打印会把 `if (x) return;` 的语句体拆到下一行、把 `/* @__PURE__ */ new Error(...)` 折成 `Error(...)`、
            // 并把缩进换成空格。所以四条模式都按空白与可选注解容错，并且校验与替换共用同一条模式——
            // 匹配不上仍然构建失败，不保留"替换静默失配"这条路。
            const entry = /function preload\(baseModule, deps, importerUrl\) \{/;
            const seenCheck = /if \(dep in seen\)\s*return;/;
            const cssLoad = /if \(isCss\)\s*return new Promise\(\(res, rej\) => \{/;
            const cssError = /link\.addEventListener\("error", \(\) => rej\((?:\/\* @__PURE__ \*\/ )?(?:new )?Error\(`Unable to preload CSS for \$\{dep\}`\)\)\);\s*\}\);/;
            const missing = [entry, seenCheck, cssLoad, cssError].find((part) => !part.test(code));
            if (missing) {
                throw new Error(`Vite preload helper changed; update the resource preload adapter (missing ${missing})`);
            }
            return {
                code:
                    'import { PageResourceError, warmPreloadResources } from "@/lib/module-preload";\n' +
                    code
                        .replace(
                            entry,
                            "async function preload(baseModule, deps, importerUrl) {\n" +
                                "try {\n" +
                                "await warmPreloadResources((deps || []).map(dep => new URL(assetsURL(dep, importerUrl), importerUrl || import.meta.url).href));\n" +
                                "} catch (error) { return handlePreloadError(error); }\n",
                        )
                        // When two imports need the same CSS, both wait for it. A failed link can be recreated on retry.
                        .replace(seenCheck, "if (dep in seen) return seen[dep] === true ? undefined : seen[dep];")
                        .replace(cssLoad, "if (isCss) return (seen[dep] = new Promise((res, rej) => {")
                        .replace(cssError, 'link.addEventListener("error", () => { delete seen[dep]; link.remove(); rej(new PageResourceError(dep, "页面样式加载失败")); });\n        }));'),
                map: null,
            };
        },
    };
}
