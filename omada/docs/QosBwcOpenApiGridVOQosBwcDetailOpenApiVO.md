# QosBwcOpenApiGridVOQosBwcDetailOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]QosBwcDetailOpenApiVO**](QosBwcDetailOpenApiVO.md) | Items on the current page. | [optional] 
**SupportByDsLiteAndMapE** | Pointer to **bool** | Whether this feature is supported for the DS-Lite or Map-E WAN connection types. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewQosBwcOpenApiGridVOQosBwcDetailOpenApiVO

`func NewQosBwcOpenApiGridVOQosBwcDetailOpenApiVO() *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO`

NewQosBwcOpenApiGridVOQosBwcDetailOpenApiVO instantiates a new QosBwcOpenApiGridVOQosBwcDetailOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQosBwcOpenApiGridVOQosBwcDetailOpenApiVOWithDefaults

`func NewQosBwcOpenApiGridVOQosBwcDetailOpenApiVOWithDefaults() *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO`

NewQosBwcOpenApiGridVOQosBwcDetailOpenApiVOWithDefaults instantiates a new QosBwcOpenApiGridVOQosBwcDetailOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) GetData() []QosBwcDetailOpenApiVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) GetDataOk() (*[]QosBwcDetailOpenApiVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) SetData(v []QosBwcDetailOpenApiVO)`

SetData sets Data field to given value.

### HasData

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetSupportByDsLiteAndMapE

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) GetSupportByDsLiteAndMapE() bool`

GetSupportByDsLiteAndMapE returns the SupportByDsLiteAndMapE field if non-nil, zero value otherwise.

### GetSupportByDsLiteAndMapEOk

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) GetSupportByDsLiteAndMapEOk() (*bool, bool)`

GetSupportByDsLiteAndMapEOk returns a tuple with the SupportByDsLiteAndMapE field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportByDsLiteAndMapE

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) SetSupportByDsLiteAndMapE(v bool)`

SetSupportByDsLiteAndMapE sets SupportByDsLiteAndMapE field to given value.

### HasSupportByDsLiteAndMapE

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) HasSupportByDsLiteAndMapE() bool`

HasSupportByDsLiteAndMapE returns a boolean if a field has been set.

### GetTotalRows

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *QosBwcOpenApiGridVOQosBwcDetailOpenApiVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


