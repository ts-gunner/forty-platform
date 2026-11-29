import Taro from "@tarojs/taro";
import { API_PREFIX_URL } from "@/constant/global";
import storage from "@/utils/storage";

interface CrmExportParams {
  entityId: string;
  userId?: string;
}

/**
 * 下载 CRM 数据表格到微信临时文件。
 */
export const downloadCrmValueExcel = async ({
  entityId,
  userId,
}: CrmExportParams) => {
  if (!API_PREFIX_URL) {
    throw new Error("后端服务地址未配置");
  }

  const query = [`entityId=${encodeURIComponent(entityId)}`];
  if (userId) {
    query.push(`userId=${encodeURIComponent(userId)}`);
  }

  const token = await storage.getItem("token");
  const response = await Taro.downloadFile({
    url: `${API_PREFIX_URL}/crm/value/export?${query.join("&")}`,
    header: token ? { Authorization: token } : {},
  });

  if (response.statusCode !== 200) {
    throw new Error(`下载失败(${response.statusCode})`);
  }

  const headers = (response as any).header || {};
  const contentType = headers["Content-Type"] || headers["content-type"] || "";
  if (contentType.includes("application/json")) {
    throw new Error("导出失败，请稍后重试");
  }

  return response.tempFilePath;
};
