# UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]QueryUrlFilteringOpenApiVO**](QueryUrlFilteringOpenApiVO.md) | Items on the current page. | [optional] 
**SupportCategory** | Pointer to **bool** | Whether category is supported of the Content filtering. | [optional] 
**SupportKeyword** | Pointer to **bool** | Whether keyword is supported of the Content filtering. | [optional] 
**SupportMultiMethods** | Pointer to **bool** | Whether multi methods(categories/whiteList/blackList) is supported of the Content filtering. | [optional] 
**SupportMultiSources** | Pointer to **bool** | Whether multi sources is supported of the Content filtering. | [optional] 
**SupportTimeSchedule** | Pointer to **bool** | Whether time schedule is supported of the Content filtering. | [optional] 
**SupportWireless** | Pointer to **bool** | Whether SSID is supported of the Content filtering. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 
**UpdateTime** | Pointer to **int64** | The updateTime of current device.(updateTime in seconds) | [optional] 

## Methods

### NewUrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO

`func NewUrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO() *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO`

NewUrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO instantiates a new UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVOWithDefaults

`func NewUrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVOWithDefaults() *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO`

NewUrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVOWithDefaults instantiates a new UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetData() []QueryUrlFilteringOpenApiVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetDataOk() (*[]QueryUrlFilteringOpenApiVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetData(v []QueryUrlFilteringOpenApiVO)`

SetData sets Data field to given value.

### HasData

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetSupportCategory

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportCategory() bool`

GetSupportCategory returns the SupportCategory field if non-nil, zero value otherwise.

### GetSupportCategoryOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportCategoryOk() (*bool, bool)`

GetSupportCategoryOk returns a tuple with the SupportCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportCategory

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetSupportCategory(v bool)`

SetSupportCategory sets SupportCategory field to given value.

### HasSupportCategory

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasSupportCategory() bool`

HasSupportCategory returns a boolean if a field has been set.

### GetSupportKeyword

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportKeyword() bool`

GetSupportKeyword returns the SupportKeyword field if non-nil, zero value otherwise.

### GetSupportKeywordOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportKeywordOk() (*bool, bool)`

GetSupportKeywordOk returns a tuple with the SupportKeyword field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportKeyword

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetSupportKeyword(v bool)`

SetSupportKeyword sets SupportKeyword field to given value.

### HasSupportKeyword

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasSupportKeyword() bool`

HasSupportKeyword returns a boolean if a field has been set.

### GetSupportMultiMethods

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportMultiMethods() bool`

GetSupportMultiMethods returns the SupportMultiMethods field if non-nil, zero value otherwise.

### GetSupportMultiMethodsOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportMultiMethodsOk() (*bool, bool)`

GetSupportMultiMethodsOk returns a tuple with the SupportMultiMethods field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMultiMethods

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetSupportMultiMethods(v bool)`

SetSupportMultiMethods sets SupportMultiMethods field to given value.

### HasSupportMultiMethods

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasSupportMultiMethods() bool`

HasSupportMultiMethods returns a boolean if a field has been set.

### GetSupportMultiSources

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportMultiSources() bool`

GetSupportMultiSources returns the SupportMultiSources field if non-nil, zero value otherwise.

### GetSupportMultiSourcesOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportMultiSourcesOk() (*bool, bool)`

GetSupportMultiSourcesOk returns a tuple with the SupportMultiSources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportMultiSources

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetSupportMultiSources(v bool)`

SetSupportMultiSources sets SupportMultiSources field to given value.

### HasSupportMultiSources

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasSupportMultiSources() bool`

HasSupportMultiSources returns a boolean if a field has been set.

### GetSupportTimeSchedule

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportTimeSchedule() bool`

GetSupportTimeSchedule returns the SupportTimeSchedule field if non-nil, zero value otherwise.

### GetSupportTimeScheduleOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportTimeScheduleOk() (*bool, bool)`

GetSupportTimeScheduleOk returns a tuple with the SupportTimeSchedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportTimeSchedule

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetSupportTimeSchedule(v bool)`

SetSupportTimeSchedule sets SupportTimeSchedule field to given value.

### HasSupportTimeSchedule

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasSupportTimeSchedule() bool`

HasSupportTimeSchedule returns a boolean if a field has been set.

### GetSupportWireless

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportWireless() bool`

GetSupportWireless returns the SupportWireless field if non-nil, zero value otherwise.

### GetSupportWirelessOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetSupportWirelessOk() (*bool, bool)`

GetSupportWirelessOk returns a tuple with the SupportWireless field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportWireless

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetSupportWireless(v bool)`

SetSupportWireless sets SupportWireless field to given value.

### HasSupportWireless

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasSupportWireless() bool`

HasSupportWireless returns a boolean if a field has been set.

### GetTotalRows

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.

### GetUpdateTime

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetUpdateTime() int64`

GetUpdateTime returns the UpdateTime field if non-nil, zero value otherwise.

### GetUpdateTimeOk

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) GetUpdateTimeOk() (*int64, bool)`

GetUpdateTimeOk returns a tuple with the UpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateTime

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) SetUpdateTime(v int64)`

SetUpdateTime sets UpdateTime field to given value.

### HasUpdateTime

`func (o *UrlFilteringOpenApiGridVOQueryUrlFilteringOpenApiVO) HasUpdateTime() bool`

HasUpdateTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


