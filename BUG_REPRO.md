Bug 是什么：存储层把内部实体指针直接交给服务层和导出调用方，导出结果与内存存储共享可变对象。

如何触发：先创建一套房源、租客、合同和账单，导出完整快照；修改快照中的房源标题和账单状态，再次导出。并发重复导出，同时更新房源，可稳定触发同一共享对象被多个 goroutine 读写。

错误信息：`exported property aliases store state`；加 `-race` 运行并发用例时报告 `WARNING: DATA RACE`，最终还可能出现 `final bill status = "paid", want unpaid`。
