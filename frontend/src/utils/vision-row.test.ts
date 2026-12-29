import { describe, expect, it } from "vitest";
import { buildSourceRegions } from "./overlay-layout";
import { compactVisionText, visionDocument, visionRow } from "./vision-row";

const size = { x: 56, y: 92, width: 1022, height: 31 };
const source = ["Help", "Status", "Jobs", "Terms", "Report an issue", "Privacy", "Your settings", "@ 2026 Example Inc."];
const blocks = [
  [12, 5, 52, 24], [94, 5, 89, 24], [211, 5, 52, 24], [293, 5, 83, 24],
  [405, 6, 139, 23], [572, 3, 88, 27], [712, 3, 134, 27], [859, 7, 141, 23],
].map(([x,y,w,h], i) => ({x:x!/size.width, y:y!/size.height, width:w!/size.width, height:h!/size.height, text:source[i]!}));
const labels = ["帮助", "状态", "招聘", "条款", "反馈问题", "隐私", "您的设置", "© 2026 Example Inc."];

describe("horizontal screenshot results", () => {
  it("keeps the row relative to its selection and leaves copyright, icons and separators visible", () => {
    const preview = visionRow(blocks, size, labels.join("\n"))!;
    const final = visionRow(blocks, size, labels.join(" | "))!;
    expect(preview).toEqual(final);
    expect(preview.map(b => b.text)).toEqual(labels.slice(0,-1));
    expect(preview[0]!.bounds.x).toBe(12);
    expect(preview[5]!.bounds.x + preview[5]!.bounds.width).toBeLessThan(670);
    expect(preview[6]!.bounds.x).toBe(712);
    expect(new Set(preview.map(b => b.bounds.y + b.height/2)).size).toBe(1);
    expect(visionRow(blocks,size,labels.slice(0,-1).join(" | "))).toEqual(preview);
    expect(visionRow(blocks,{width:2044,height:62},labels.join("\n"))![0]!.bounds.x).toBe(24);
  });

  it("does not paint a mismatched row or shrink long labels until illegible", () => {
    expect(visionRow(blocks,size,labels.slice(0,4).join("\n"))).toBeNull();
    expect(visionRow(blocks,size,["过长".repeat(10),...labels.slice(1)].join("\n"))).toBeNull();
    expect(visionRow(blocks.slice().reverse(),size,labels.join("\n"))).toBeNull();
    expect(visionRow([{...blocks[0]!, y:0, height:.25},...blocks.slice(1)],size,labels.join("\n"))).toBeNull();
    expect(visionRow([{...blocks[0]!, text:"New 1234"},...blocks.slice(1)],size,labels.join("\n"))).toBeNull();
  });

  it("only compacts short labels that fit inside a wide shallow selection", () => {
    expect(compactVisionText(labels.join("\n"),size)).toContain("帮助   ·   状态");
    expect(compactVisionText(labels.join("\n"),{width:350,height:200})).toBeNull();
    expect(compactVisionText(labels.join("\n"),size,()=>2000)).toBeNull();
  });
});

describe("screenshot paragraph alignment", () => {
  const sources = [
    {text:"Your account was accessed on December 20 at 8:42 PM using", x:.1,y:.1,width:.8,height:.035},
    {text:"the sign-in button.", x:.1,y:.14,width:.42,height:.035},
    {text:"reader@example.com",x:.1,y:.4,width:.3,height:.035},
    {text:"Email address",x:.1,y:.45,width:.3,height:.035},
    {text:"Open your account",x:.35,y:.7,width:.3,height:.035}
  ];
  const regions = buildSourceRegions(sources,{width:680,height:550});
  const body = "您于 12 月 20 日晚上 8:42 使用登录按钮访问了账号。\n\nreader@example.com\n电子邮箱\n\n打开账号";
  const render = (text: string, stream = false) => visionDocument(sources, regions, text, "to-zh", stream);

  it("matches wrapped lines and localized dates while preserving the address", () => {
    const result = render(body)!;
    expect(result.blocks.map(b => b.text)).toEqual([body.split("\n")[0], "电子邮箱", "打开账号"]);
    expect(result.blocks[0]!.bounds.height).toBeGreaterThan(35);
    expect(render("您于 12 月",true)).toBeNull();
    expect(render(body.replace("8:42","8:45"))!.blocks.map(b => b.text)).toEqual(["电子邮箱", "打开账号"]);
    expect(render(body.replace("电子邮箱\n",""))?.partial).toBe(true);
  });
});
