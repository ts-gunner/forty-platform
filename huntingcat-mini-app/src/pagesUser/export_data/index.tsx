import { withGlobalLayout } from "@/components/AppLayout";
import HeaderBodyFooterLayout from "@/components/layout/HeaderFooterLayout";
import { CRM_ROLE_NAME, CRM_TABLE_CODE } from "@/constant/global";
import { getEntityByKey } from "@/services/steins-admin/crmEntityController";
import { getUserListByRoleKey } from "@/services/steins-admin/systemUserController";
import { Dispatch, RootState } from "@/store";
import { cn, handleResponse, Notify } from "@/utils/common";
import { downloadCrmValueExcel } from "@/utils/download";
import { Button, Text, View } from "@tarojs/components";
import Taro, { useDidShow } from "@tarojs/taro";
import { useState } from "react";
import { useDispatch, useSelector } from "react-redux";
import { AtIcon } from "taro-ui";

type ExportScope = "all" | "user";

function ExportDataPage() {
  const dispatch = useDispatch<Dispatch>();
  const entityVo = useSelector((state: RootState) => state.crmModel.entityVo);
  const [scope, setScope] = useState<ExportScope>("all");
  const [entityId, setEntityId] = useState("");
  const [employees, setEmployees] = useState<API.UserVo[]>([]);
  const [selectedUserId, setSelectedUserId] = useState("");
  const [loadingEmployees, setLoadingEmployees] = useState(false);
  const [exporting, setExporting] = useState(false);

  const resolveEntityId = async () => {
    if (entityId) {
      return entityId;
    }
    if (entityVo?.entityId) {
      setEntityId(entityVo.entityId);
      return entityVo.entityId;
    }

    const resp = await getEntityByKey({ entityKey: CRM_TABLE_CODE });
    if (resp?.code !== 200 || !resp.data?.entityId) {
      throw new Error(resp?.msg || "获取客户实体失败");
    }
    dispatch.crmModel.setEntityVo(resp.data);
    setEntityId(resp.data.entityId);
    return resp.data.entityId;
  };

  const loadEmployees = async () => {
    setLoadingEmployees(true);
    const resp = await getUserListByRoleKey({
      roleKey: CRM_ROLE_NAME,
      pageSize: 9999,
    });
    handleResponse({
      resp,
      onSuccess: (data) => {
        setEmployees(data.list || []);
      },
      onError: () => {
        Notify.fail("获取员工列表失败：" + resp.msg);
      },
      onFinish: () => {
        setLoadingEmployees(false);
      },
    });
  };

  useDidShow(() => {
    resolveEntityId().catch((error) => {
      Notify.fail(error?.message || "获取客户实体失败");
    });
    loadEmployees();
  });

  const handleExport = async () => {
    if (exporting) {
      return;
    }
    if (scope === "user" && !selectedUserId) {
      Taro.showToast({ title: "请选择要导出的员工", icon: "none" });
      return;
    }

    setExporting(true);
    Taro.showLoading({ title: "正在生成表格...", mask: true });
    try {
      const targetEntityId = await resolveEntityId();
      const filePath = await downloadCrmValueExcel({
        entityId: targetEntityId,
        userId: scope === "user" ? selectedUserId : undefined,
      });
      Taro.hideLoading();
      await Taro.openDocument({
        filePath,
        fileType: "xlsx",
        showMenu: true,
      });
    } catch (error: any) {
      Taro.hideLoading();
      Taro.showToast({
        title: error?.message || error?.errMsg || "导出失败",
        icon: "none",
      });
    } finally {
      setExporting(false);
    }
  };

  return (
    <HeaderBodyFooterLayout
      title="导出数据"
      FooterRender={
        <View className="bg-white px-4 py-3 border-t border-gray-100">
          <Button
            className={cn(
              "w-full h-11 rounded-full text-white font-semibold border-none",
              scope === "user" && !selectedUserId
                ? "bg-gray-300"
                : "bg-active",
            )}
            disabled={exporting}
            loading={exporting}
            onClick={handleExport}
          >
            导出表格
          </Button>
        </View>
      }
    >
      <View className="min-h-screen bg-gray-50 p-4">
        <View className="bg-white rounded-xl p-4 shadow-sm">
          <Text className="text-base font-semibold text-gray-800">
            导出范围
          </Text>
          <View className="mt-4 grid grid-cols-2 gap-3">
            <ScopeOption
              active={scope === "all"}
              title="全部数据"
              description="导出所有员工的数据"
              icon="folder"
              onClick={() => setScope("all")}
            />
            <ScopeOption
              active={scope === "user"}
              title="指定员工"
              description="仅导出选中员工的数据"
              icon="user"
              onClick={() => setScope("user")}
            />
          </View>

          {scope === "user" && (
            <View className="mt-5">
              <Text className="text-sm text-gray-500">选择员工</Text>
              {loadingEmployees ? (
                <View className="py-8 flex justify-center">
                  <Text className="text-sm text-gray-400">员工加载中...</Text>
                </View>
              ) : employees.length === 0 ? (
                <View className="py-8 flex justify-center">
                  <Text className="text-sm text-gray-400">暂无可选员工</Text>
                </View>
              ) : (
                <View className="mt-3 flex flex-col gap-2">
                  {employees.map((employee, index) => {
                    const active = selectedUserId === employee.userId;
                    return (
                      <View
                        key={employee.userId || employee.account || index}
                        className={cn(
                          "flex items-center justify-between rounded-xl border px-3 py-3 active:opacity-70",
                          active
                            ? "border-active bg-red-50"
                            : "border-gray-100 bg-gray-50",
                        )}
                        onClick={() => {
                          setSelectedUserId(employee.userId || "");
                        }}
                      >
                        <View className="flex flex-col">
                          <Text className="text-sm font-medium text-gray-800">
                            {employee.nickName ||
                              employee.account ||
                              "未命名员工"}
                          </Text>
                          {employee.account && (
                            <Text className="text-xs text-gray-400 mt-1">
                              账号：{employee.account}
                            </Text>
                          )}
                        </View>
                        <View
                          className={cn(
                            "h-5 w-5 rounded-full border flex items-center justify-center",
                            active
                              ? "border-active bg-active"
                              : "border-gray-300 bg-white",
                          )}
                        >
                          {active && (
                            <AtIcon
                              value="check"
                              size="12"
                              className="text-white"
                            />
                          )}
                        </View>
                      </View>
                    );
                  })}
                </View>
              )}
            </View>
          )}
        </View>

        <View className="mt-4 bg-white rounded-xl p-4 shadow-sm">
          <View className="flex items-center gap-2">
            <AtIcon
              value="file-generic"
              size="18"
              className="text-active"
            />
            <Text className="text-sm font-semibold text-gray-800">
              导出说明
            </Text>
          </View>
          <Text className="block mt-2 text-xs text-gray-500 leading-5">
            导出的文件为 Excel 表格（.xlsx），包含客户字段、所属业务员和创建时间。导出后可直接在微信中打开或转发。
          </Text>
        </View>
      </View>
    </HeaderBodyFooterLayout>
  );
}

const ScopeOption = ({
  active,
  title,
  description,
  icon,
  onClick,
}: {
  active: boolean;
  title: string;
  description: string;
  icon: string;
  onClick: () => void;
}) => {
  return (
    <View
      className={cn(
        "rounded-xl border-2 p-3 active:opacity-80",
        active
          ? "border-active bg-active text-white"
          : "border-gray-200 bg-white text-gray-800",
      )}
      onClick={onClick}
    >
      <View className="flex items-center justify-between">
        <AtIcon
          value={icon}
          size="20"
          className={active ? "text-white" : "text-gray-400"}
        />
        <View
          className={cn(
            "h-4 w-4 rounded-full border flex items-center justify-center",
            active ? "border-white" : "border-gray-300",
          )}
        >
          {active && <View className="h-2 w-2 rounded-full bg-white" />}
        </View>
      </View>
      <Text className="block mt-3 text-sm font-semibold">{title}</Text>
      <Text
        className={cn(
          "block mt-1 text-xs",
          active ? "text-white/70" : "text-gray-500",
        )}
      >
        {description}
      </Text>
    </View>
  );
};

export default withGlobalLayout(ExportDataPage);
