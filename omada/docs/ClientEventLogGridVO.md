# ClientEventLogGridVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]ClientLogQueryResultDTO**](ClientLogQueryResultDTO.md) | Items on the current page. | [optional] 
**LogStatistic** | Pointer to [**ClientLogStatisticVO**](ClientLogStatisticVO.md) | Per-module event counts for the client logs. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewClientEventLogGridVO

`func NewClientEventLogGridVO() *ClientEventLogGridVO`

NewClientEventLogGridVO instantiates a new ClientEventLogGridVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientEventLogGridVOWithDefaults

`func NewClientEventLogGridVOWithDefaults() *ClientEventLogGridVO`

NewClientEventLogGridVOWithDefaults instantiates a new ClientEventLogGridVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *ClientEventLogGridVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *ClientEventLogGridVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *ClientEventLogGridVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *ClientEventLogGridVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *ClientEventLogGridVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *ClientEventLogGridVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *ClientEventLogGridVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *ClientEventLogGridVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *ClientEventLogGridVO) GetData() []ClientLogQueryResultDTO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ClientEventLogGridVO) GetDataOk() (*[]ClientLogQueryResultDTO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ClientEventLogGridVO) SetData(v []ClientLogQueryResultDTO)`

SetData sets Data field to given value.

### HasData

`func (o *ClientEventLogGridVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetLogStatistic

`func (o *ClientEventLogGridVO) GetLogStatistic() ClientLogStatisticVO`

GetLogStatistic returns the LogStatistic field if non-nil, zero value otherwise.

### GetLogStatisticOk

`func (o *ClientEventLogGridVO) GetLogStatisticOk() (*ClientLogStatisticVO, bool)`

GetLogStatisticOk returns a tuple with the LogStatistic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogStatistic

`func (o *ClientEventLogGridVO) SetLogStatistic(v ClientLogStatisticVO)`

SetLogStatistic sets LogStatistic field to given value.

### HasLogStatistic

`func (o *ClientEventLogGridVO) HasLogStatistic() bool`

HasLogStatistic returns a boolean if a field has been set.

### GetTotalRows

`func (o *ClientEventLogGridVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *ClientEventLogGridVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *ClientEventLogGridVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *ClientEventLogGridVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


