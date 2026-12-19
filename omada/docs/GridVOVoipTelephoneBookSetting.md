# GridVOVoipTelephoneBookSetting

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]VoipTelephoneBookSetting**](VoipTelephoneBookSetting.md) | Items on the current page. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewGridVOVoipTelephoneBookSetting

`func NewGridVOVoipTelephoneBookSetting() *GridVOVoipTelephoneBookSetting`

NewGridVOVoipTelephoneBookSetting instantiates a new GridVOVoipTelephoneBookSetting object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGridVOVoipTelephoneBookSettingWithDefaults

`func NewGridVOVoipTelephoneBookSettingWithDefaults() *GridVOVoipTelephoneBookSetting`

NewGridVOVoipTelephoneBookSettingWithDefaults instantiates a new GridVOVoipTelephoneBookSetting object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *GridVOVoipTelephoneBookSetting) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *GridVOVoipTelephoneBookSetting) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *GridVOVoipTelephoneBookSetting) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *GridVOVoipTelephoneBookSetting) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *GridVOVoipTelephoneBookSetting) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *GridVOVoipTelephoneBookSetting) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *GridVOVoipTelephoneBookSetting) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *GridVOVoipTelephoneBookSetting) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *GridVOVoipTelephoneBookSetting) GetData() []VoipTelephoneBookSetting`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GridVOVoipTelephoneBookSetting) GetDataOk() (*[]VoipTelephoneBookSetting, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GridVOVoipTelephoneBookSetting) SetData(v []VoipTelephoneBookSetting)`

SetData sets Data field to given value.

### HasData

`func (o *GridVOVoipTelephoneBookSetting) HasData() bool`

HasData returns a boolean if a field has been set.

### GetTotalRows

`func (o *GridVOVoipTelephoneBookSetting) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *GridVOVoipTelephoneBookSetting) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *GridVOVoipTelephoneBookSetting) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *GridVOVoipTelephoneBookSetting) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


