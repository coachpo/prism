import { expect, it } from "vitest";
import { ApiError } from "@/lib/api/request";
import { getModelSaveErrorMessage } from "./modelSaveFeedback";

it("identifies conflicting image routes without exposing server diagnostics", () => {
  const error = new ApiError("internal detail", 409, null, null, "openai_image_operations_conflict", {
    referring_model_ids: ["entry"],
    target_model_ids: ["child"],
    terminal_targets: [{ id: 8, endpoint_name: "图像服务", position: 2 }],
  });
  const message = getModelSaveErrorMessage(error);
  expect(message).toMatch(/图片能力.*entry.*child.*图像服务/);
  expect(message).toContain("图像服务（位置 3）");
  expect(message).not.toMatch(/internal detail|openai_image_operations|名称是否已使用/);
});
