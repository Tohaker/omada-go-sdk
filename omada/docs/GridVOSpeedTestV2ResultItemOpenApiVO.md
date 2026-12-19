# GridVOSpeedTestV2ResultItemOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]SpeedTestV2ResultItemOpenApiVO**](SpeedTestV2ResultItemOpenApiVO.md) | Items on the current page. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewGridVOSpeedTestV2ResultItemOpenApiVO

`func NewGridVOSpeedTestV2ResultItemOpenApiVO() *GridVOSpeedTestV2ResultItemOpenApiVO`

NewGridVOSpeedTestV2ResultItemOpenApiVO instantiates a new GridVOSpeedTestV2ResultItemOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGridVOSpeedTestV2ResultItemOpenApiVOWithDefaults

`func NewGridVOSpeedTestV2ResultItemOpenApiVOWithDefaults() *GridVOSpeedTestV2ResultItemOpenApiVO`

NewGridVOSpeedTestV2ResultItemOpenApiVOWithDefaults instantiates a new GridVOSpeedTestV2ResultItemOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) GetData() []SpeedTestV2ResultItemOpenApiVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) GetDataOk() (*[]SpeedTestV2ResultItemOpenApiVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) SetData(v []SpeedTestV2ResultItemOpenApiVO)`

SetData sets Data field to given value.

### HasData

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetTotalRows

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *GridVOSpeedTestV2ResultItemOpenApiVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


