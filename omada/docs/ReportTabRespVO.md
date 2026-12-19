# ReportTabRespVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ReportTabVOs** | Pointer to [**[]ReportTab**](ReportTab.md) | List of report tabs | [optional] 
**TabsLimited** | Pointer to **bool** | Whether adding new report tabs is restricted | [optional] 

## Methods

### NewReportTabRespVO

`func NewReportTabRespVO() *ReportTabRespVO`

NewReportTabRespVO instantiates a new ReportTabRespVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewReportTabRespVOWithDefaults

`func NewReportTabRespVOWithDefaults() *ReportTabRespVO`

NewReportTabRespVOWithDefaults instantiates a new ReportTabRespVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReportTabVOs

`func (o *ReportTabRespVO) GetReportTabVOs() []ReportTab`

GetReportTabVOs returns the ReportTabVOs field if non-nil, zero value otherwise.

### GetReportTabVOsOk

`func (o *ReportTabRespVO) GetReportTabVOsOk() (*[]ReportTab, bool)`

GetReportTabVOsOk returns a tuple with the ReportTabVOs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReportTabVOs

`func (o *ReportTabRespVO) SetReportTabVOs(v []ReportTab)`

SetReportTabVOs sets ReportTabVOs field to given value.

### HasReportTabVOs

`func (o *ReportTabRespVO) HasReportTabVOs() bool`

HasReportTabVOs returns a boolean if a field has been set.

### GetTabsLimited

`func (o *ReportTabRespVO) GetTabsLimited() bool`

GetTabsLimited returns the TabsLimited field if non-nil, zero value otherwise.

### GetTabsLimitedOk

`func (o *ReportTabRespVO) GetTabsLimitedOk() (*bool, bool)`

GetTabsLimitedOk returns a tuple with the TabsLimited field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTabsLimited

`func (o *ReportTabRespVO) SetTabsLimited(v bool)`

SetTabsLimited sets TabsLimited field to given value.

### HasTabsLimited

`func (o *ReportTabRespVO) HasTabsLimited() bool`

HasTabsLimited returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


