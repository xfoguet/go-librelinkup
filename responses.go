package go_librelinkup

// LoginResponse represents the authentication response
type LoginResponse struct {
	Status int               `json:"status"`
	Data   LoginResponseData `json:"data"`
}

type LoginResponseData struct {
	User               User               `json:"user"`
	Messages           MessagesCount      `json:"messages"`
	Notifications      NotificationsCount `json:"notifications"`
	AuthTicket         AuthTicket         `json:"authTicket"`
	Invitations        interface{}        `json:"invitations"`
	TrustedDeviceToken string             `json:"trustedDeviceToken"`
}

type User struct {
	ID                    string                 `json:"id"`
	FirstName             string                 `json:"firstName"`
	LastName              string                 `json:"lastName"`
	Email                 string                 `json:"email"`
	Country               string                 `json:"country"`
	UILanguage            string                 `json:"uiLanguage"`
	CommunicationLanguage string                 `json:"communicationLanguage"`
	AccountType           string                 `json:"accountType"`
	UOM                   string                 `json:"uom"`
	DateFormat            string                 `json:"dateFormat"`
	TimeFormat            string                 `json:"timeFormat"`
	EmailDay              []int                  `json:"emailDay"`
	System                System                 `json:"system"`
	Details               map[string]interface{} `json:"details"`
	TwoFactor             TwoFactor              `json:"twoFactor"`
	Created               int64                  `json:"created"`
	LastLogin             int64                  `json:"lastLogin"`
	Programs              map[string]interface{} `json:"programs"`
	DateOfBirth           int64                  `json:"dateOfBirth"`
	Practices             map[string]interface{} `json:"practices"`
	Devices               map[string]Device      `json:"devices"`
	Consents              Consents               `json:"consents"`
}

type System struct {
	Messages SystemMessages `json:"messages"`
}

type SystemMessages struct {
	AppReviewBanner                  int64  `json:"appReviewBanner"`
	FirstUsePhoenix                  int64  `json:"firstUsePhoenix"`
	FirstUsePhoenixReportsDataMerged int64  `json:"firstUsePhoenixReportsDataMerged"`
	LLUGettingStartedBanner          int64  `json:"lluGettingStartedBanner"`
	LLUNewFeatureModal               int64  `json:"lluNewFeatureModal"`
	LVWebPostRelease                 string `json:"lvWebPostRelease"`
	StreamingTourMandatory           int64  `json:"streamingTourMandatory"`
}

type TwoFactor struct {
	PrimaryMethod   string `json:"primaryMethod"`
	PrimaryValue    string `json:"primaryValue"`
	SecondaryMethod string `json:"secondaryMethod"`
	SecondaryValue  string `json:"secondaryValue"`
}

type Device struct {
	ID         string `json:"id"`
	Nickname   string `json:"nickname"`
	SN         string `json:"sn"`
	Type       int    `json:"type"`
	UploadDate int64  `json:"uploadDate"`
}

type Consents struct {
	RealWorldEvidence RealWorldEvidence `json:"realWorldEvidence"`
}

type RealWorldEvidence struct {
	PolicyAccept int64                      `json:"policyAccept"`
	TOUAccept    int64                      `json:"touAccept"`
	History      []RealWorldEvidenceHistory `json:"history"`
}

type RealWorldEvidenceHistory struct {
	PolicyAccept int64 `json:"policyAccept"`
}

type MessagesCount struct {
	Unread int `json:"unread"`
}

type NotificationsCount struct {
	Unresolved int `json:"unresolved"`
}

type AuthTicket struct {
	Token    string `json:"token"`
	Expires  int64  `json:"expires"`
	Duration int64  `json:"duration"`
}

// CGMResponse represents the continuous glucose monitoring data response
type CGMResponse struct {
	Status int        `json:"status"`
	Data   CGMData    `json:"data"`
	Ticket AuthTicket `json:"ticket"`
}

type CGMData struct {
	Connection    Connection       `json:"connection"`
	ActiveSensors []ActiveSensor   `json:"activeSensors"`
	GraphData     []GraphDataPoint `json:"graphData"`
}

type ActiveSensor struct {
	Sensor Sensor        `json:"sensor"`
	Device PatientDevice `json:"device"`
}

type GraphDataPoint struct {
	FactoryTimestamp string `json:"FactoryTimestamp"`
	Timestamp        string `json:"Timestamp"`
	Type             int    `json:"type"`
	ValueInMgPerDl   int    `json:"ValueInMgPerDl"`
	MeasurementColor int    `json:"MeasurementColor"`
	GlucoseUnits     int    `json:"GlucoseUnits"`
	Value            int    `json:"Value"`
	IsHigh           bool   `json:"isHigh"`
	IsLow            bool   `json:"isLow"`
}

// ConnectionsResponse represents the connections/patients response
type ConnectionsResponse struct {
	Status int          `json:"status"`
	Data   []Connection `json:"data"`
	Ticket AuthTicket   `json:"ticket"`
}

type Connection struct {
	ID                 string             `json:"id"`
	PatientID          string             `json:"patientId"`
	Country            string             `json:"country"`
	Status             int                `json:"status"`
	FirstName          string             `json:"firstName"`
	LastName           string             `json:"lastName"`
	TargetLow          int                `json:"targetLow"`
	TargetHigh         int                `json:"targetHigh"`
	UOM                int                `json:"uom"`
	Sensor             Sensor             `json:"sensor"`
	AlarmRules         AlarmRules         `json:"alarmRules"`
	GlucoseMeasurement GlucoseMeasurement `json:"glucoseMeasurement"`
	GlucoseItem        GlucoseMeasurement `json:"glucoseItem"`
	GlucoseAlarm       interface{}        `json:"glucoseAlarm"`
	PatientDevice      PatientDevice      `json:"patientDevice"`
	Created            int64              `json:"created"`
}

type Sensor struct {
	DeviceID string `json:"deviceId"`
	SN       string `json:"sn"`
	A        int64  `json:"a"`
	W        int    `json:"w"`
	PT       int    `json:"pt"`
}

type AlarmRules struct {
	C   bool                   `json:"c"`
	H   AlarmThreshold         `json:"h"`
	F   FixedAlarm             `json:"f"`
	L   AlarmThreshold         `json:"l"`
	ND  NoDataAlarm            `json:"nd"`
	P   int                    `json:"p"`
	R   int                    `json:"r"`
	STD map[string]interface{} `json:"std"`
}

type AlarmThreshold struct {
	On   bool    `json:"on"`
	TH   int     `json:"th"`
	THMM float64 `json:"thmm"`
	D    int     `json:"d"`
	TL   int     `json:"tl,omitempty"`
	TLMM float64 `json:"tlmm,omitempty"`
	F    float64 `json:"f,omitempty"`
}

type FixedAlarm struct {
	TH   int     `json:"th"`
	THMM float64 `json:"thmm"`
	D    int     `json:"d"`
	TL   int     `json:"tl"`
	TLMM float64 `json:"tlmm"`
}

type NoDataAlarm struct {
	I int `json:"i"`
	R int `json:"r"`
	L int `json:"l"`
}

type GlucoseMeasurement struct {
	FactoryTimestamp string      `json:"FactoryTimestamp"`
	Timestamp        string      `json:"Timestamp"`
	Type             int         `json:"type"`
	ValueInMgPerDl   int         `json:"ValueInMgPerDl"`
	TrendArrow       int         `json:"TrendArrow"`
	TrendMessage     interface{} `json:"TrendMessage"`
	MeasurementColor int         `json:"MeasurementColor"`
	GlucoseUnits     int         `json:"GlucoseUnits"`
	Value            int         `json:"Value"`
	IsHigh           bool        `json:"isHigh"`
	IsLow            bool        `json:"isLow"`
}

type PatientDevice struct {
	DID                 string              `json:"did"`
	DTID                int                 `json:"dtid"`
	V                   string              `json:"v"`
	LL                  int                 `json:"ll"`
	HL                  int                 `json:"hl"`
	U                   int64               `json:"u"`
	FixedLowAlarmValues FixedLowAlarmValues `json:"fixedLowAlarmValues"`
	Alarms              bool                `json:"alarms"`
}

type FixedLowAlarmValues struct {
	Mgdl int `json:"mgdl"`
}
