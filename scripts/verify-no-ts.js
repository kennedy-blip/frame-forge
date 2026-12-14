import fs from 'node:fs';import path from 'node:path';
const root=process.cwd(),skip=new Set(['node_modules','dist','.git','.gradle','target','build']);
let bad=[];
function walk(dir){for(const ent of fs.readdirSync(dir,{withFileTypes:true})){if(ent.isDirectory()){if(!skip.has(ent.name))walk(path.join(dir,ent.name));continue;}const p=path.join(dir,ent.name),rel=path.relative(root,p);if(/\.tsx?$/.test(ent.name)||ent.name==='tsconfig.json'){bad.push(rel);continue;}if(/\.(vue|js|html)$/.test(ent.name)){const s=fs.readFileSync(p,'utf8');if(/lang\s*=\s*["']ts["']/.test(s))bad.push(rel+' (lang=ts)');}}}
walk(root);if(bad.length){console.error('TypeScript artifacts found:',...bad);process.exit(1);}console.log('Zero-TypeScript audit passed.');
