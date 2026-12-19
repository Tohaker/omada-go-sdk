# UploadFirmwareResInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The ID returned from uploading the upgrade file. | [optional] 
**LimitSize** | Pointer to **int64** | The total limit size of the uploaded firmware in this controller, in MB. If the uploaded firmware exceeds this limit, other properties will be null. | [optional] 
**ResolveStatus** | Pointer to **int32** | The resolve status of the uploaded firmware model, 0: upload success and resolve success, 1: upload success but resolve failed. If resolve failed, please use the id returned to edit the model for the uploaded firmware by API: /openapi/v1/{omadacId}/upgrade/firmwares/{firmwareId}, or record of this firmware will not be returned from API: /openapi/v1/{omadacId}/upgrade/firmwares. | [optional] 

## Methods

### NewUploadFirmwareResInfo

`func NewUploadFirmwareResInfo() *UploadFirmwareResInfo`

NewUploadFirmwareResInfo instantiates a new UploadFirmwareResInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUploadFirmwareResInfoWithDefaults

`func NewUploadFirmwareResInfoWithDefaults() *UploadFirmwareResInfo`

NewUploadFirmwareResInfoWithDefaults instantiates a new UploadFirmwareResInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UploadFirmwareResInfo) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UploadFirmwareResInfo) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UploadFirmwareResInfo) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UploadFirmwareResInfo) HasId() bool`

HasId returns a boolean if a field has been set.

### GetLimitSize

`func (o *UploadFirmwareResInfo) GetLimitSize() int64`

GetLimitSize returns the LimitSize field if non-nil, zero value otherwise.

### GetLimitSizeOk

`func (o *UploadFirmwareResInfo) GetLimitSizeOk() (*int64, bool)`

GetLimitSizeOk returns a tuple with the LimitSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitSize

`func (o *UploadFirmwareResInfo) SetLimitSize(v int64)`

SetLimitSize sets LimitSize field to given value.

### HasLimitSize

`func (o *UploadFirmwareResInfo) HasLimitSize() bool`

HasLimitSize returns a boolean if a field has been set.

### GetResolveStatus

`func (o *UploadFirmwareResInfo) GetResolveStatus() int32`

GetResolveStatus returns the ResolveStatus field if non-nil, zero value otherwise.

### GetResolveStatusOk

`func (o *UploadFirmwareResInfo) GetResolveStatusOk() (*int32, bool)`

GetResolveStatusOk returns a tuple with the ResolveStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolveStatus

`func (o *UploadFirmwareResInfo) SetResolveStatus(v int32)`

SetResolveStatus sets ResolveStatus field to given value.

### HasResolveStatus

`func (o *UploadFirmwareResInfo) HasResolveStatus() bool`

HasResolveStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


