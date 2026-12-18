import { enableAutoUnmount, flushPromises, mount } from "@vue/test-utils";
import { afterEach, expect, it, vi } from "vitest";
import PinControls from "./PinControls.vue";

enableAutoUnmount(afterEach);
afterEach(() => { delete window.go; });

function pins(count: number) {
  const app = {
    ActivePinCount: vi.fn(async () => count),
    RestorePins: vi.fn(async () => {}),
    ClosePins: vi.fn(async () => {})
  };
  window.go = { desktop: { App: app } } as unknown as Window["go"];
  return app;
}

it("stays hidden without native pins in the browser or desktop", async () => {
  const wrapper = mount(PinControls, { props: { locale: "zh-CN" } });
  await flushPromises();
  expect(wrapper.find("section").exists()).toBe(false);
  const api = pins(0);
  window.dispatchEvent(new Event("focus"));
  await flushPromises();
  expect(api.ActivePinCount).toHaveBeenCalledOnce();
  expect(wrapper.find("section").exists()).toBe(false);
});

it("restores interaction immediately and requires confirmation before closing all pins", async () => {
  const api = pins(2);
  const wrapper = mount(PinControls, { props: { locale: "zh-CN" } });
  await flushPromises();
  expect(wrapper.text()).toContain("桌面贴钉");
  await wrapper.get('[data-testid="restore-pins"]').trigger("click");
  await flushPromises();
  expect(api.RestorePins).toHaveBeenCalledOnce();
  expect(wrapper.text()).toContain("已恢复");
  await wrapper.get('[data-testid="close-pins"]').trigger("click");
  expect(api.ClosePins).not.toHaveBeenCalled();
  await wrapper.get("button").trigger("click");
  expect(wrapper.find('[data-testid="confirm-close-pins"]').exists()).toBe(false);
  await wrapper.setProps({ locale: "en" });
  await wrapper.get('[data-testid="close-pins"]').trigger("click");
  expect(wrapper.text()).toContain("Close all pinned images?");
  await wrapper.get('[data-testid="confirm-close-pins"]').trigger("click");
  await flushPromises();
  expect(api.ClosePins).toHaveBeenCalledOnce();
  expect(wrapper.find("section").exists()).toBe(false);
});

it("ignores stale counts, reports failure and permits retry", async () => {
  const api = pins(1);
  let finish!: (n: number) => void;
  api.ActivePinCount.mockImplementationOnce(() => new Promise(resolve => {finish = resolve;}));
  const wrapper = mount(PinControls, { props: { locale: "en" } });
  window.dispatchEvent(new Event("focus"));
  await flushPromises();
  finish(0);
  await flushPromises();
  api.RestorePins.mockRejectedValueOnce(new Error("hidden native failure"));
  await wrapper.get('[data-testid="restore-pins"]').trigger("click");
  await flushPromises();
  expect(wrapper.text()).toContain("Try again");
  expect(wrapper.text()).not.toContain("hidden native failure");
  await wrapper.get('[data-testid="restore-pins"]').trigger("click");
  await flushPromises();
  expect(wrapper.text()).toContain("interactive again");
});
