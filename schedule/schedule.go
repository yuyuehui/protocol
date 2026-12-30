// Copyright © 2023 OpenIM. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package schedule

import (
	"github.com/openimsdk/tools/errs"
)

// ScheduleRepeatInfo Check 重复规则参数校验
func (x *ScheduleRepeatInfo) Check() error {
	if x.RepeatType == "" {
		return nil // 不重复，允许为空
	}

	// 验证重复类型
	validRepeatTypes := map[string]bool{
		"daily":   true,
		"weekly":  true,
		"monthly": true,
		"yearly":  true,
	}
	if !validRepeatTypes[x.RepeatType] {
		return errs.ErrArgs.WrapMsg("repeatType must be one of: daily, weekly, monthly, yearly")
	}

	// 验证间隔
	if x.Interval <= 0 {
		return errs.ErrArgs.WrapMsg("interval must be greater than 0")
	}

	// 验证单位类型
	if x.UnitType == "" {
		return errs.ErrArgs.WrapMsg("unitType is required when repeatType is set")
	}
	validUnitTypes := map[string]bool{
		"day":     true,
		"weekday": true,
		"week":    true,
		"month":   true,
		"year":    true,
	}
	if !validUnitTypes[x.UnitType] {
		return errs.ErrArgs.WrapMsg("unitType must be one of: day, weekday, week, month, year")
	}

	// 验证重复类型和单位类型的匹配
	if x.RepeatType == "daily" && x.UnitType != "day" && x.UnitType != "weekday" {
		return errs.ErrArgs.WrapMsg("when repeatType is daily, unitType must be day or weekday")
	}
	if x.RepeatType == "weekly" && x.UnitType != "week" {
		return errs.ErrArgs.WrapMsg("when repeatType is weekly, unitType must be week")
	}
	if x.RepeatType == "monthly" && x.UnitType != "month" {
		return errs.ErrArgs.WrapMsg("when repeatType is monthly, unitType must be month")
	}
	if x.RepeatType == "yearly" && x.UnitType != "year" {
		return errs.ErrArgs.WrapMsg("when repeatType is yearly, unitType must be year")
	}

	// 验证每周重复的星期几
	// 当 repeatType 为 weekly 时，必须指定 repeatDaysOfWeek
	if x.RepeatType == "weekly" && len(x.RepeatDaysOfWeek) == 0 {
		return errs.ErrArgs.WrapMsg("repeatDaysOfWeek is required when repeatType is weekly")
	}
	// 当 unitType 为 weekday 时，应该指定工作日（周一到周五）
	if x.UnitType == "weekday" && len(x.RepeatDaysOfWeek) == 0 {
		// 允许不指定，系统会自动使用周一到周五
	}
	// 验证 repeatDaysOfWeek 的值范围（0-6）
	for _, day := range x.RepeatDaysOfWeek {
		if day < 0 || day > 6 {
			return errs.ErrArgs.WrapMsg("repeatDaysOfWeek values must be between 0 (Sunday) and 6 (Saturday)")
		}
	}

	// 验证每月重复的具体日期
	// 当 repeatType 为 monthly 时，必须指定 repeatDaysOfMonth
	if x.RepeatType == "monthly" && len(x.RepeatDaysOfMonth) == 0 {
		return errs.ErrArgs.WrapMsg("repeatDaysOfMonth is required when repeatType is monthly")
	}
	// 验证 repeatDaysOfMonth 的值范围（1-31）
	for _, day := range x.RepeatDaysOfMonth {
		if day < 1 || day > 31 {
			return errs.ErrArgs.WrapMsg("repeatDaysOfMonth values must be between 1 and 31")
		}
	}

	// 验证按年重复的月份和日期
	// 当 repeatType 为 yearly 时，必须指定 repeatMonth 和 repeatDayOfMonth
	if x.RepeatType == "yearly" {
		if x.RepeatMonth < 1 || x.RepeatMonth > 12 {
			return errs.ErrArgs.WrapMsg("repeatMonth must be between 1 and 12 when repeatType is yearly")
		}
		if x.RepeatDayOfMonth < 1 || x.RepeatDayOfMonth > 31 {
			return errs.ErrArgs.WrapMsg("repeatDayOfMonth must be between 1 and 31 when repeatType is yearly")
		}
		// 按闰年取每月最大天数：允许 2 月 29 日，拒绝 2 月 30/31 日、4 月 31 日等不存在的日期
		maxDays := [...]int32{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
		if x.RepeatDayOfMonth > maxDays[x.RepeatMonth-1] {
			return errs.ErrArgs.WrapMsg("repeatDayOfMonth does not exist in repeatMonth when repeatType is yearly")
		}
	}

	// 验证结束条件：endDate 和 repeatTimes 不能同时设置
	if x.EndDate > 0 && x.RepeatTimes > 0 {
		return errs.ErrArgs.WrapMsg("endDate and repeatTimes cannot be set at the same time")
	}

	// 验证结束日期
	if x.EndDate > 0 {
		// endDate 应该是未来的时间戳
		// 这里不强制验证，因为可能是历史数据
	}

	// 验证重复次数
	if x.RepeatTimes < 0 {
		return errs.ErrArgs.WrapMsg("repeatTimes must be greater than or equal to 0")
	}
	if x.RepeatTimes > 0 && x.RepeatTimes > 1000 {
		return errs.ErrArgs.WrapMsg("repeatTimes cannot exceed 1000")
	}

	return nil
}

// MeetingSettings Check 会议设置参数校验
func (x *MeetingSettings) Check() error {
	// 如果启用了密码，必须提供密码且密码长度在4-6位之间
	if x.EnablePassword {
		if x.Password == "" {
			return errs.ErrArgs.WrapMsg("password is required when enablePassword is true")
		}
		// 验证密码长度（4-6位数字）
		if len(x.Password) < 4 || len(x.Password) > 6 {
			return errs.ErrArgs.WrapMsg("password must be 4-6 digits")
		}
		// 验证密码是否为纯数字
		for _, c := range x.Password {
			if c < '0' || c > '9' {
				return errs.ErrArgs.WrapMsg("password must be numeric")
			}
		}
	}
	// 如果 callReminder 是指定成员，必须提供 callReminderUserIDs
	if x.CallReminder == CallReminderType_CALL_REMINDER_SPECIFIED {
		if len(x.CallReminderUserIDs) == 0 {
			return errs.ErrArgs.WrapMsg("callReminderUserIDs is required when callReminder is SPECIFIED")
		}
	}
	return nil
}

// CreateScheduleReq Check 创建日程请求参数校验
func (x *CreateScheduleReq) Check() error {
	// creatorUserID 可选，如果为空则由服务端从 context 中获取
	if x.Title == "" {
		return errs.ErrArgs.WrapMsg("title is empty")
	}
	if x.StartTime <= 0 {
		return errs.ErrArgs.WrapMsg("startTime is invalid")
	}
	if x.EndTime <= x.StartTime {
		return errs.ErrArgs.WrapMsg("endTime must be greater than startTime")
	}
	// 设置默认类型为日程
	if x.Type == ScheduleType_SCHEDULE || x.Type == 0 {
		x.Type = ScheduleType_SCHEDULE
		// 如果是日程类型，清空会议设置
		if x.MeetingSettings != nil {
			x.MeetingSettings = nil
		}
	} else if x.Type == ScheduleType_MEETING {
		// 如果是会议类型，必须提供会议设置
		if x.MeetingSettings == nil {
			return errs.ErrArgs.WrapMsg("meetingSettings is required when type is MEETING")
		}
		// 验证会议设置
		if err := x.MeetingSettings.Check(); err != nil {
			return err
		}
	} else {
		return errs.ErrArgs.WrapMsg("invalid schedule type")
	}
	// 验证重复规则
	if x.RepeatInfo != nil {
		if err := x.RepeatInfo.Check(); err != nil {
			return err
		}
	}
	return nil
}

// UpdateScheduleReq Check 更新日程请求参数校验
func (x *UpdateScheduleReq) Check() error {
	if x.ScheduleID == "" {
		return errs.ErrArgs.WrapMsg("scheduleID is empty")
	}
	// operatorUserID 可选，如果不传则使用 context 中的当前用户
	// 如果提供了时间，需要校验时间有效性
	if x.StartTime != nil && x.EndTime != nil {
		if *x.StartTime <= 0 {
			return errs.ErrArgs.WrapMsg("startTime is invalid")
		}
		if *x.EndTime <= *x.StartTime {
			return errs.ErrArgs.WrapMsg("endTime must be greater than startTime")
		}
	}
	// 如果提供了类型，需要校验类型和会议设置的一致性
	if x.Type != nil {
		scheduleType := ScheduleType(*x.Type)
		if scheduleType == ScheduleType_MEETING {
			// 如果是会议类型，必须提供会议设置
			if x.MeetingSettings == nil {
				return errs.ErrArgs.WrapMsg("meetingSettings is required when type is MEETING")
			}
			// 验证会议设置
			if err := x.MeetingSettings.Check(); err != nil {
				return err
			}
		} else if scheduleType == ScheduleType_SCHEDULE {
			// 如果是日程类型，清空会议设置
			if x.MeetingSettings != nil {
				return errs.ErrArgs.WrapMsg("meetingSettings should be nil when type is SCHEDULE")
			}
		} else {
			return errs.ErrArgs.WrapMsg("invalid schedule type")
		}
	} else if x.MeetingSettings != nil {
		// 如果提供了会议设置但没有提供类型，需要验证会议设置
		if err := x.MeetingSettings.Check(); err != nil {
			return err
		}
	}
	// 验证重复规则
	if x.RepeatInfo != nil {
		if err := x.RepeatInfo.Check(); err != nil {
			return err
		}
	}
	// 验证修改范围（基本校验，详细校验在服务端根据原日程是否有重复规则来判断）
	if x.UpdateScope != nil {
		scope := *x.UpdateScope
		if scope < UpdateScope_UPDATE_SCOPE_UNSPECIFIED || scope > UpdateScope_UPDATE_SCOPE_ALL {
			return errs.ErrArgs.WrapMsg("updateScope is invalid")
		}
	}
	return x.checkClearFields()
}

// UpdateScheduleReq.ClearFields 可用的字段名，与对应 repeated 字段的 JSON 名一致。
const (
	ClearFieldAttachmentURLs  = "attachmentURLs"
	ClearFieldAttendeeUserIDs = "attendeeUserIDs"
	ClearFieldReminders       = "reminders"
)

func (x *UpdateScheduleReq) clearableFieldLens() map[string]int {
	return map[string]int{
		ClearFieldAttachmentURLs:  len(x.AttachmentURLs),
		ClearFieldAttendeeUserIDs: len(x.AttendeeUserIDs),
		ClearFieldReminders:       len(x.Reminders),
	}
}

func (x *UpdateScheduleReq) checkClearFields() error {
	lens := x.clearableFieldLens()
	for _, field := range x.ClearFields {
		n, ok := lens[field]
		if !ok {
			return errs.ErrArgs.WrapMsg("clearFields contains unknown field", "field", field)
		}
		if n > 0 {
			return errs.ErrArgs.WrapMsg("field is both cleared and set", "field", field)
		}
	}
	return nil
}

func (x *UpdateScheduleReq) hasClearField(field string) bool {
	for _, f := range x.ClearFields {
		if f == field {
			return true
		}
	}
	return false
}

// MarkClearFields 把明确传入的空数组（非 nil）记录到 ClearFields。
// 必须在 JSON 解码之后、protobuf 编码之前调用（SDK 发送前、API 网关转发前），否则清空意图会在 gRPC 传输中丢失。
func (x *UpdateScheduleReq) MarkClearFields() {
	mark := func(field string, explicitEmpty bool) {
		if explicitEmpty && !x.hasClearField(field) {
			x.ClearFields = append(x.ClearFields, field)
		}
	}
	mark(ClearFieldAttachmentURLs, x.AttachmentURLs != nil && len(x.AttachmentURLs) == 0)
	mark(ClearFieldAttendeeUserIDs, x.AttendeeUserIDs != nil && len(x.AttendeeUserIDs) == 0)
	mark(ClearFieldReminders, x.Reminders != nil && len(x.Reminders) == 0)
}

// ApplyClearFields 在服务端把 ClearFields 还原为非 nil 的空数组，
// 使"字段 != nil 表示传入、空数组表示清空"的判断在 gRPC 之后依然成立。
func (x *UpdateScheduleReq) ApplyClearFields() {
	if x.hasClearField(ClearFieldAttachmentURLs) && x.AttachmentURLs == nil {
		x.AttachmentURLs = []string{}
	}
	if x.hasClearField(ClearFieldAttendeeUserIDs) && x.AttendeeUserIDs == nil {
		x.AttendeeUserIDs = []string{}
	}
	if x.hasClearField(ClearFieldReminders) && x.Reminders == nil {
		x.Reminders = []int32{}
	}
}

// DeleteScheduleReq Check 删除日程请求参数校验
func (x *DeleteScheduleReq) Check() error {
	if x.ScheduleID == "" {
		return errs.ErrArgs.WrapMsg("scheduleID is empty")
	}
	// operatorUserID 可选，如果不传则使用 context 中的当前用户
	// 验证删除范围（基本校验，详细校验在服务端根据原日程是否有重复规则来判断）
	if x.DeleteScope != nil {
		scope := *x.DeleteScope
		if scope < DeleteScope_DELETE_SCOPE_UNSPECIFIED || scope > DeleteScope_DELETE_SCOPE_ALL {
			return errs.ErrArgs.WrapMsg("deleteScope is invalid")
		}
	}
	return nil
}

// GetScheduleReq Check 查询日程详情请求参数校验
func checkMeetingLinkageRequest(scheduleID, operatorUserID string) error {
	if scheduleID == "" {
		return errs.ErrArgs.WrapMsg("scheduleID is empty")
	}
	if operatorUserID == "" {
		return errs.ErrArgs.WrapMsg("operatorUserID is empty")
	}
	return nil
}

func (x *CompleteScheduleByMeetingReq) Check() error {
	return checkMeetingLinkageRequest(x.ScheduleID, x.OperatorUserID)
}

func (x *CancelScheduleByMeetingReq) Check() error {
	return checkMeetingLinkageRequest(x.ScheduleID, x.OperatorUserID)
}

func (x *DeleteScheduleByMeetingReq) Check() error {
	return checkMeetingLinkageRequest(x.ScheduleID, x.OperatorUserID)
}

func (x *AddScheduleAttendeesByMeetingReq) Check() error {
	if err := checkMeetingLinkageRequest(x.ScheduleID, x.OperatorUserID); err != nil {
		return err
	}
	if len(x.UserIDs) == 0 {
		return errs.ErrArgs.WrapMsg("userIDs is empty")
	}
	for _, userID := range x.UserIDs {
		if userID == "" {
			return errs.ErrArgs.WrapMsg("userIDs contains an empty userID")
		}
	}
	return nil
}

func (x *GetScheduleReq) Check() error {
	if x.ScheduleID == "" {
		return errs.ErrArgs.WrapMsg("scheduleID is empty")
	}
	if x.UserID == "" {
		return errs.ErrArgs.WrapMsg("userID is empty")
	}
	return nil
}

// GetSchedulesReq Check 查询日程列表请求参数校验
func (x *GetSchedulesReq) Check() error {
	// userID 可选，如果不传则使用 context 中的当前用户
	if x.StartTime > 0 && x.EndTime > 0 {
		if x.EndTime <= x.StartTime {
			return errs.ErrArgs.WrapMsg("endTime must be greater than startTime")
		}
	}
	if x.Pagination != nil {
		if x.Pagination.PageNumber < 1 {
			return errs.ErrArgs.WrapMsg("pageNumber is invalid")
		}
		if x.Pagination.ShowNumber < 1 {
			return errs.ErrArgs.WrapMsg("showNumber is invalid")
		}
	}
	return nil
}

// GetMyRoomBookingsReq Check 查询我的会议室预定列表请求参数校验
func (x *GetMyRoomBookingsReq) Check() error {
	if x.Pagination != nil {
		if x.Pagination.PageNumber < 1 {
			return errs.ErrArgs.WrapMsg("pageNumber is invalid")
		}
		if x.Pagination.ShowNumber < 1 {
			return errs.ErrArgs.WrapMsg("showNumber is invalid")
		}
	}
	return nil
}

// AcceptScheduleReq Check 接受日程邀请请求参数校验
func (x *AcceptScheduleReq) Check() error {
	if x.ScheduleID == "" {
		return errs.ErrArgs.WrapMsg("scheduleID is empty")
	}
	if x.UserID == "" {
		return errs.ErrArgs.WrapMsg("userID is empty")
	}
	return nil
}

// RejectScheduleReq Check 拒绝日程邀请请求参数校验
func (x *RejectScheduleReq) Check() error {
	if x.ScheduleID == "" {
		return errs.ErrArgs.WrapMsg("scheduleID is empty")
	}
	if x.UserID == "" {
		return errs.ErrArgs.WrapMsg("userID is empty")
	}
	return nil
}

// SetReminderReq Check 设置提醒请求参数校验
func (x *SetReminderReq) Check() error {
	if x.ScheduleID == "" {
		return errs.ErrArgs.WrapMsg("scheduleID is empty")
	}
	if x.UserID == "" {
		return errs.ErrArgs.WrapMsg("userID is empty")
	}
	return nil
}

// CheckConflictReq Check 查询日程冲突请求参数校验
func (x *CheckConflictReq) Check() error {
	if len(x.UserIDs) == 0 {
		return errs.ErrArgs.WrapMsg("userIDs is required")
	}
	if x.StartTime <= 0 {
		return errs.ErrArgs.WrapMsg("startTime is invalid")
	}
	if x.EndTime <= x.StartTime {
		return errs.ErrArgs.WrapMsg("endTime must be greater than startTime")
	}
	return nil
}

// CompareSchedulesReq Check 对比日程参数校验
func (x *CompareSchedulesReq) Check() error {
	if x.OtherUserID == "" {
		return errs.ErrArgs.WrapMsg("otherUserID is required")
	}
	if x.StartTime <= 0 {
		return errs.ErrArgs.WrapMsg("startTime is invalid")
	}
	if x.EndTime <= x.StartTime {
		return errs.ErrArgs.WrapMsg("endTime must be greater than startTime")
	}
	return nil
}

// GetScheduleDatesReq Check 查询某个月有参与日程的日期列表请求参数校验
func (x *GetScheduleDatesReq) Check() error {
	// userID 可选，如果不传则使用 context 中的当前用户
	if x.Year <= 0 {
		return errs.ErrArgs.WrapMsg("year is invalid")
	}
	if x.Month < 1 || x.Month > 12 {
		return errs.ErrArgs.WrapMsg("month must be between 1 and 12")
	}
	return nil
}

// GetScheduleMonthViewReq Check 查询某个月每天的所有日程请求参数校验
func (x *GetScheduleMonthViewReq) Check() error {
	// userID 可选，如果不传则使用 context 中的当前用户
	if x.Year <= 0 {
		return errs.ErrArgs.WrapMsg("year is invalid")
	}
	if x.Month < 1 || x.Month > 12 {
		return errs.ErrArgs.WrapMsg("month must be between 1 and 12")
	}
	return nil
}

// CreateScheduleMessageReq Check 发送日程消息到聊天请求参数校验
func (x *CreateScheduleMessageReq) Check() error {
	if len(x.ScheduleIDs) == 0 {
		return errs.ErrArgs.WrapMsg("scheduleIDs is empty, at least one scheduleID is required")
	}
	// 发送模式：0=创建日程发送消息（默认），1=转发消息
	// sendMode=0：用 userIDs 创建群聊并发送消息
	// sendMode=1：userIDs 每个人发消息，groupIDs 分别发群消息（可以同时存在）
	sendMode := x.SendMode
	if sendMode == 0 {
		sendMode = 0 // 默认创建日程发送消息模式
	}
	// 创建日程发送消息模式（sendMode=0）：userIDs 必填
	if sendMode == 0 {
		if len(x.UserIDs) == 0 {
			return errs.ErrArgs.WrapMsg("userIDs is required when sendMode is 0 (create group and send message)")
		}
		// 创建日程发送消息模式不支持 groupIDs
		if len(x.GroupIDs) > 0 {
			return errs.ErrArgs.WrapMsg("groupIDs is not supported when sendMode is 0 (create group and send message)")
		}
	} else if sendMode == 1 {
		// 转发模式（sendMode=1）：userIDs 和 groupIDs 可以同时设置
		// 如果同时设置，会先发送到 userIDs（单聊），再发送到 groupIDs（群聊）
	} else {
		return errs.ErrArgs.WrapMsg("invalid sendMode, must be 0 (create group and send message) or 1 (forward message)")
	}
	return nil
}

// InitScheduleGroupsReq Check 初始化日程分组请求参数校验
func (x *InitScheduleGroupsReq) Check() error {
	if x.OwnerUserID == "" {
		return errs.ErrArgs.WrapMsg("ownerUserID is empty")
	}
	return nil
}

// GetAllScheduleGroupsReq Check 获取所有日程分组请求参数校验
func (x *GetAllScheduleGroupsReq) Check() error {
	if x.OwnerUserID == "" {
		return errs.ErrArgs.WrapMsg("ownerUserID is empty")
	}
	return nil
}

// CreateScheduleGroupReq Check 创建日程分组请求参数校验
func (x *CreateScheduleGroupReq) Check() error {
	if x.OwnerUserID == "" {
		return errs.ErrArgs.WrapMsg("ownerUserID is empty")
	}
	if x.GroupName == "" {
		return errs.ErrArgs.WrapMsg("groupName is required")
	}
	return nil
}

// UpdateScheduleGroupReq Check 更新日程分组请求参数校验
func (x *UpdateScheduleGroupReq) Check() error {
	if x.GroupID == "" {
		return errs.ErrArgs.WrapMsg("groupID is required")
	}
	return nil
}

// DeleteScheduleGroupReq Check 删除日程分组请求参数校验
func (x *DeleteScheduleGroupReq) Check() error {
	if x.GroupID == "" {
		return errs.ErrArgs.WrapMsg("groupID is required")
	}
	return nil
}

// GetScheduleGroupDetailReq Check 获取日程分组详情请求参数校验
func (x *GetScheduleGroupDetailReq) Check() error {
	if x.ScheduleGroupID == "" {
		return errs.ErrArgs.WrapMsg("scheduleGroupID is required")
	}
	return nil
}

// JoinScheduleReq Check 加入日程请求参数校验
func (x *JoinScheduleReq) Check() error {
	if x.ScheduleID == "" {
		return errs.ErrArgs.WrapMsg("scheduleID is required")
	}
	// userID 可选，如果不传则使用 context 中的当前用户
	return nil
}

// SendScheduleNotificationsByIDsReq Check 根据日程IDs发送通知请求参数校验
func (x *SendScheduleNotificationsByIDsReq) Check() error {
	if len(x.ScheduleIDs) == 0 {
		return errs.ErrArgs.WrapMsg("scheduleIDs is required and cannot be empty")
	}
	return nil
}

const (
	adminHandoverMaxItems = 200 // 管理员交接单次最多处理的日程/分组数
	adminCountMaxUsers    = 100 // 管理员批量统计单次最多用户数
)

// AdminGetUserPendingSchedulesReq Check 管理员查询用户待交接日程请求参数校验
func (x *AdminGetUserPendingSchedulesReq) Check() error {
	if x.UserID == "" {
		return errs.ErrArgs.WrapMsg("userID is required")
	}
	return nil
}

// AdminCountUserPendingSchedulesReq Check 管理员批量统计用户待交接日程数量请求参数校验
func (x *AdminCountUserPendingSchedulesReq) Check() error {
	if len(x.UserIDs) == 0 {
		return errs.ErrArgs.WrapMsg("userIDs is required and cannot be empty")
	}
	if len(x.UserIDs) > adminCountMaxUsers {
		return errs.ErrArgs.WrapMsg("userIDs cannot exceed 100")
	}
	return nil
}

// AdminTransferSchedulesReq Check 管理员转移日程请求参数校验
func (x *AdminTransferSchedulesReq) Check() error {
	if x.FromUserID == "" {
		return errs.ErrArgs.WrapMsg("fromUserID is required")
	}
	if x.ToUserID == "" {
		return errs.ErrArgs.WrapMsg("toUserID is required")
	}
	if x.FromUserID == x.ToUserID {
		return errs.ErrArgs.WrapMsg("toUserID cannot be the same as fromUserID")
	}
	total := len(x.ScheduleIDs) + len(x.GroupIDs)
	if total == 0 {
		return errs.ErrArgs.WrapMsg("scheduleIDs and groupIDs cannot both be empty")
	}
	if total > adminHandoverMaxItems {
		return errs.ErrArgs.WrapMsg("scheduleIDs and groupIDs combined cannot exceed 200")
	}
	return nil
}

// AdminRemoveScheduleAttendeeReq Check 管理员移除日程参与人请求参数校验
func (x *AdminRemoveScheduleAttendeeReq) Check() error {
	if x.UserID == "" {
		return errs.ErrArgs.WrapMsg("userID is required")
	}
	if len(x.ScheduleIDs) == 0 && !x.RemoveFromSharedGroups {
		return errs.ErrArgs.WrapMsg("scheduleIDs cannot be empty when removeFromSharedGroups is false")
	}
	if len(x.ScheduleIDs) > adminHandoverMaxItems {
		return errs.ErrArgs.WrapMsg("scheduleIDs cannot exceed 200")
	}
	return nil
}

// AdminCancelSchedulesReq Check 管理员取消日程请求参数校验
func (x *AdminCancelSchedulesReq) Check() error {
	if len(x.ScheduleIDs) == 0 {
		return errs.ErrArgs.WrapMsg("scheduleIDs is required and cannot be empty")
	}
	if len(x.ScheduleIDs) > adminHandoverMaxItems {
		return errs.ErrArgs.WrapMsg("scheduleIDs cannot exceed 200")
	}
	return nil
}
