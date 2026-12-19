# EventLogGridVOEventLogOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]EventLogOpenApiVO**](EventLogOpenApiVO.md) | Items on the current page. | [optional] 
**EventLogStat** | Pointer to [**EventLogStatOpenApiVO**](EventLogStatOpenApiVO.md) | Event log statistic. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewEventLogGridVOEventLogOpenApiVO

`func NewEventLogGridVOEventLogOpenApiVO() *EventLogGridVOEventLogOpenApiVO`

NewEventLogGridVOEventLogOpenApiVO instantiates a new EventLogGridVOEventLogOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventLogGridVOEventLogOpenApiVOWithDefaults

`func NewEventLogGridVOEventLogOpenApiVOWithDefaults() *EventLogGridVOEventLogOpenApiVO`

NewEventLogGridVOEventLogOpenApiVOWithDefaults instantiates a new EventLogGridVOEventLogOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *EventLogGridVOEventLogOpenApiVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *EventLogGridVOEventLogOpenApiVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *EventLogGridVOEventLogOpenApiVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *EventLogGridVOEventLogOpenApiVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *EventLogGridVOEventLogOpenApiVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *EventLogGridVOEventLogOpenApiVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *EventLogGridVOEventLogOpenApiVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *EventLogGridVOEventLogOpenApiVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *EventLogGridVOEventLogOpenApiVO) GetData() []EventLogOpenApiVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *EventLogGridVOEventLogOpenApiVO) GetDataOk() (*[]EventLogOpenApiVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *EventLogGridVOEventLogOpenApiVO) SetData(v []EventLogOpenApiVO)`

SetData sets Data field to given value.

### HasData

`func (o *EventLogGridVOEventLogOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetEventLogStat

`func (o *EventLogGridVOEventLogOpenApiVO) GetEventLogStat() EventLogStatOpenApiVO`

GetEventLogStat returns the EventLogStat field if non-nil, zero value otherwise.

### GetEventLogStatOk

`func (o *EventLogGridVOEventLogOpenApiVO) GetEventLogStatOk() (*EventLogStatOpenApiVO, bool)`

GetEventLogStatOk returns a tuple with the EventLogStat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventLogStat

`func (o *EventLogGridVOEventLogOpenApiVO) SetEventLogStat(v EventLogStatOpenApiVO)`

SetEventLogStat sets EventLogStat field to given value.

### HasEventLogStat

`func (o *EventLogGridVOEventLogOpenApiVO) HasEventLogStat() bool`

HasEventLogStat returns a boolean if a field has been set.

### GetTotalRows

`func (o *EventLogGridVOEventLogOpenApiVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *EventLogGridVOEventLogOpenApiVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *EventLogGridVOEventLogOpenApiVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *EventLogGridVOEventLogOpenApiVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


