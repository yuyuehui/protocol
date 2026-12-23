package schedule

import (
	"encoding/json"
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestScheduleRepeatInfoCheckYearlyDate(t *testing.T) {
	cases := []struct {
		month, day int32
		ok         bool
	}{
		{2, 29, true},
		{2, 30, false},
		{2, 31, false},
		{4, 31, false},
		{6, 31, false},
		{9, 31, false},
		{11, 31, false},
		{1, 31, true},
		{12, 31, true},
		{4, 30, true},
	}
	for _, c := range cases {
		info := &ScheduleRepeatInfo{RepeatType: "yearly", UnitType: "year", Interval: 1, RepeatMonth: c.month, RepeatDayOfMonth: c.day}
		err := info.Check()
		if c.ok && err != nil {
			t.Fatalf("%d-%d should be valid, got %v", c.month, c.day, err)
		}
		if !c.ok && err == nil {
			t.Fatalf("%d-%d should be invalid", c.month, c.day)
		}
	}
}

func TestUpdateScheduleReqClearFieldsSurviveProtobuf(t *testing.T) {
	var req UpdateScheduleReq
	body := `{"scheduleID":"s1","reminders":[],"attendeeUserIDs":[],"attachmentURLs":null}`
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatal(err)
	}
	req.MarkClearFields()
	req.MarkClearFields()
	if err := req.Check(); err != nil {
		t.Fatalf("check failed: %v", err)
	}
	b, err := proto.Marshal(&req)
	if err != nil {
		t.Fatal(err)
	}
	var got UpdateScheduleReq
	if err := proto.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Reminders != nil || got.AttendeeUserIDs != nil {
		t.Fatal("protobuf should drop empty repeated fields, clearFields is required")
	}
	got.ApplyClearFields()
	if got.Reminders == nil || len(got.Reminders) != 0 {
		t.Fatalf("reminders should be explicit empty, got %#v", got.Reminders)
	}
	if got.AttendeeUserIDs == nil || len(got.AttendeeUserIDs) != 0 {
		t.Fatalf("attendeeUserIDs should be explicit empty, got %#v", got.AttendeeUserIDs)
	}
	if got.AttachmentURLs != nil {
		t.Fatalf("attachmentURLs was not sent and must stay nil, got %#v", got.AttachmentURLs)
	}
	if len(got.ClearFields) != 2 {
		t.Fatalf("clearFields should be deduplicated, got %v", got.ClearFields)
	}
}

func TestUpdateScheduleReqClearFieldsCheck(t *testing.T) {
	conflict := &UpdateScheduleReq{ScheduleID: "s1", Reminders: []int32{1}, ClearFields: []string{ClearFieldReminders}}
	if conflict.Check() == nil {
		t.Fatal("clearing and setting the same field should fail")
	}
	unknown := &UpdateScheduleReq{ScheduleID: "s1", ClearFields: []string{"title"}}
	if unknown.Check() == nil {
		t.Fatal("unknown clear field should fail")
	}
	ok := &UpdateScheduleReq{ScheduleID: "s1", ClearFields: []string{ClearFieldAttachmentURLs}}
	if err := ok.Check(); err != nil {
		t.Fatalf("valid clear field rejected: %v", err)
	}
}

func TestAdminTransferSchedulesReqCheck(t *testing.T) {
	ok := &AdminTransferSchedulesReq{FromUserID: "a", ToUserID: "b", ScheduleIDs: []string{"s1"}}
	if err := ok.Check(); err != nil {
		t.Fatal(err)
	}
	okGroupOnly := &AdminTransferSchedulesReq{FromUserID: "a", ToUserID: "b", GroupIDs: []string{"g1"}}
	if err := okGroupOnly.Check(); err != nil {
		t.Fatal(err)
	}
	okMax := &AdminTransferSchedulesReq{FromUserID: "a", ToUserID: "b", ScheduleIDs: make([]string, 150), GroupIDs: make([]string, 50)}
	if err := okMax.Check(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []*AdminTransferSchedulesReq{
		{FromUserID: "", ToUserID: "b", ScheduleIDs: []string{"s1"}},
		{FromUserID: "a", ToUserID: "", ScheduleIDs: []string{"s1"}},
		{FromUserID: "a", ToUserID: "a", ScheduleIDs: []string{"s1"}},
		{FromUserID: "a", ToUserID: "b"},                                                                 // 什么都没选
		{FromUserID: "a", ToUserID: "b", ScheduleIDs: make([]string, 201)},                               // 超 200
		{FromUserID: "a", ToUserID: "b", ScheduleIDs: make([]string, 150), GroupIDs: make([]string, 51)}, // 合计超 200
	} {
		if bad.Check() == nil {
			t.Fatalf("want error for %+v", bad)
		}
	}
}

func TestAdminRemoveScheduleAttendeeReqCheck(t *testing.T) {
	for _, ok := range []*AdminRemoveScheduleAttendeeReq{
		{UserID: "u", ScheduleIDs: []string{"s1"}},
		{UserID: "u", RemoveFromSharedGroups: true}, // 只移出共享日历
		{UserID: "u", ScheduleIDs: make([]string, 200)},
	} {
		if err := ok.Check(); err != nil {
			t.Fatalf("unexpected error for %+v: %v", ok, err)
		}
	}
	for _, bad := range []*AdminRemoveScheduleAttendeeReq{
		{UserID: "", ScheduleIDs: []string{"s1"}},
		{UserID: "u"}, // scheduleIDs 为空且不移出共享日历
		{UserID: "u", ScheduleIDs: make([]string, 201), RemoveFromSharedGroups: true}, // 超 200
	} {
		if bad.Check() == nil {
			t.Fatalf("want error for %+v", bad)
		}
	}
}

func TestAdminCancelSchedulesReqCheck(t *testing.T) {
	if err := (&AdminCancelSchedulesReq{ScheduleIDs: []string{"s1"}}).Check(); err != nil {
		t.Fatal(err)
	}
	if err := (&AdminCancelSchedulesReq{ScheduleIDs: make([]string, 200)}).Check(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []*AdminCancelSchedulesReq{
		{},
		{ScheduleIDs: make([]string, 201)},
	} {
		if bad.Check() == nil {
			t.Fatalf("want error for %+v", bad)
		}
	}
}

func TestAdminCountUserPendingSchedulesReqCheck(t *testing.T) {
	if err := (&AdminCountUserPendingSchedulesReq{UserIDs: []string{"u"}}).Check(); err != nil {
		t.Fatal(err)
	}
	if err := (&AdminCountUserPendingSchedulesReq{UserIDs: make([]string, 100)}).Check(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []*AdminCountUserPendingSchedulesReq{
		{},
		{UserIDs: make([]string, 101)},
	} {
		if bad.Check() == nil {
			t.Fatalf("want error for %+v", bad)
		}
	}
}

func TestAdminGetUserPendingSchedulesReqCheck(t *testing.T) {
	if err := (&AdminGetUserPendingSchedulesReq{UserID: "u"}).Check(); err != nil {
		t.Fatal(err)
	}
	if (&AdminGetUserPendingSchedulesReq{}).Check() == nil {
		t.Fatal("want error for empty userID")
	}
}
